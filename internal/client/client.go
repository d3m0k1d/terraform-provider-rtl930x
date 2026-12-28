package client

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"regexp"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"
)

type Config struct {
	Host     string
	Port     uint16
	Username string
	Password string
	Hostname string
	Timeout  time.Duration
}

type Client struct {
	config   Config
	client   *ssh.Client
	session  *ssh.Session
	stdout   *bufio.Reader
	stdin    io.WriteCloser
	prompt   *regexp.Regexp
	conn     net.Conn
	gate     chan struct{}
	gateHeld bool
}

var connectionGates sync.Map

func (c *Client) Connect() error { return c.ConnectContext(context.Background()) }

// ConnectContext waits for exclusive use of this endpoint within the process.
// The caller must Close the client after a successful connection.
func (c *Client) ConnectContext(ctx context.Context) (err error) {
	if c.gateHeld {
		return fmt.Errorf("client is already connected")
	}
	select {
	case <-ctx.Done():
		return fmt.Errorf("wait for switch connection: %w", ctx.Err())
	case c.gate <- struct{}{}:
	}
	c.gateHeld = true
	defer func() {
		if err != nil {
			c.Close()
		}
	}()
	if err = ctx.Err(); err != nil {
		return fmt.Errorf("wait for switch connection: %w", err)
	}
	config := &ssh.ClientConfig{
		User: c.config.Username,
		Auth: []ssh.AuthMethod{
			ssh.Password(c.config.Password),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         c.config.Timeout,
	}
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(c.config.Host, fmt.Sprintf("%d", c.config.Port)), c.config.Timeout)
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	if err := conn.SetDeadline(time.Now().Add(c.config.Timeout)); err != nil {
		_ = conn.Close()
		return fmt.Errorf("set connection deadline: %w", err)
	}
	sshConn, chans, reqs, err := ssh.NewClientConn(conn, net.JoinHostPort(c.config.Host, fmt.Sprintf("%d", c.config.Port)), config)
	if err != nil {
		_ = conn.Close()
		return fmt.Errorf("ssh handshake: %w", err)
	}
	client := ssh.NewClient(sshConn, chans, reqs)
	session, err := client.NewSession()
	if err != nil {
		_ = client.Close()
		return fmt.Errorf("create session: %w", err)
	}
	stdout, err := session.StdoutPipe()
	if err != nil {
		_ = session.Close()
		_ = client.Close()
		return fmt.Errorf("create stdout pipe: %w", err)
	}
	stdin, err := session.StdinPipe()
	if err != nil {
		_ = session.Close()
		_ = client.Close()
		return fmt.Errorf("create stdin pipe: %w", err)
	}
	modes := ssh.TerminalModes{
		ssh.ECHO:          0,
		ssh.TTY_OP_ISPEED: 14400,
		ssh.TTY_OP_OSPEED: 14400,
	}
	if err := session.RequestPty("vt100", 80, 160, modes); err != nil {
		_ = session.Close()
		_ = client.Close()
		return fmt.Errorf("request PTY: %w", err)
	}
	if err := session.Shell(); err != nil {
		_ = session.Close()
		_ = client.Close()
		return fmt.Errorf("start shell: %w", err)
	}
	c.client = client
	c.conn = conn
	c.session = session
	c.stdin = stdin
	c.stdout = bufio.NewReader(stdout)
	if _, err := c.Read(""); err != nil {
		c.Close()
		return fmt.Errorf("read initial prompt: %w", err)
	}
	return nil
}

func (c *Client) Close() {
	if c.stdin != nil {
		_ = c.stdin.Close()
	}
	if c.session != nil {
		_ = c.session.Close()
	}
	if c.client != nil {
		_ = c.client.Close()
	}
	c.stdin, c.session, c.client, c.conn, c.stdout = nil, nil, nil, nil, nil
	if c.gateHeld {
		c.gateHeld = false
		<-c.gate
	}
}

func (c *Client) Execute(command string) (string, error) {
	if c.session == nil {
		return "", fmt.Errorf("execute: client is not connected")
	}
	if err := c.conn.SetDeadline(time.Now().Add(c.config.Timeout)); err != nil {
		return "", fmt.Errorf("set command deadline: %w", err)
	}
	if _, err := c.stdin.Write([]byte(command + "\n")); err != nil {
		return "", fmt.Errorf("write command: %w", err)
	}
	output, err := c.Read(command)
	if err != nil {
		return "", err
	}
	if err := commandError(command, output); err != nil {
		return output, err
	}
	return output, nil
}

func commandError(command, output string) error {
	for _, line := range strings.Split(output, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "%") {
			return fmt.Errorf("command %q failed: %s", command, strings.TrimSpace(line))
		}
	}
	return nil
}

// Fork creates a separate client sharing endpoint-level connection coordination.
func (c *Client) Fork() *Client { return New(c.config) }
func (c *Client) Read(command string) (string, error) {
	if c.stdout == nil || c.prompt == nil {
		return "", fmt.Errorf("read: client is not initialized")
	}

	var output strings.Builder
	var line strings.Builder

	for {
		b, err := c.stdout.ReadByte()
		if err != nil {
			return "", fmt.Errorf("read output: %w", err)
		}

		switch b {
		case '\r':
			continue

		case '\n':
			output.WriteString(line.String())
			output.WriteByte('\n')
			line.Reset()

		default:
			line.WriteByte(b)
		}

		if b == '#' || b == '>' {
			if c.prompt.MatchString(strings.TrimSpace(line.String())) {
				break
			}
		}
	}

	result := strings.Trim(output.String(), "\r\n")

	first, rest, _ := strings.Cut(result, "\n")
	if command != "" && strings.TrimSpace(first) == command {
		result = rest
	}

	return result, nil
}

func (c *Client) Configure(commands ...string) error {
	for i, command := range commands {
		if _, err := c.Execute(command); err != nil {
			return fmt.Errorf("configure command %d: %w", i+1, err)
		}
	}
	return nil
}

func New(config Config) *Client {
	if config.Timeout <= 0 {
		config.Timeout = 10 * time.Second
	}
	promptPattern := `^[[:alnum:]_.-]+(?:\([^\r\n]*\))?[#>]$`
	if config.Hostname != "" {
		promptPattern = `^` + regexp.QuoteMeta(config.Hostname) + `(?:\([^\r\n]*\))?[#>]$`
	}
	endpoint := net.JoinHostPort(strings.ToLower(config.Host), fmt.Sprintf("%d", config.Port))
	gate, _ := connectionGates.LoadOrStore(endpoint, make(chan struct{}, 1))

	return &Client{
		config: config,
		prompt: regexp.MustCompile(promptPattern),
		gate:   gate.(chan struct{}),
	}
}
