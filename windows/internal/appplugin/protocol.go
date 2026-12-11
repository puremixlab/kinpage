package appplugin

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io"
)

const (
	ProtocolVersion = 1
	HostAPIVersion  = 1
	maxMessageBytes = 256 << 10
)

type Manifest struct {
	ID          string
	Version     string
	Permissions []string
}

type Message struct {
	ProtocolVersion int             `json:"protocolVersion"`
	Type            string          `json:"type"`
	HostAPIVersion  int             `json:"hostApiVersion,omitempty"`
	PluginID        string          `json:"pluginId,omitempty"`
	PluginVersion   string          `json:"pluginVersion,omitempty"`
	RequestID       string          `json:"requestId,omitempty"`
	Method          string          `json:"method,omitempty"`
	Payload         json.RawMessage `json:"payload,omitempty"`
	Status          string          `json:"status,omitempty"`
	Error           string          `json:"error,omitempty"`
}

type Pipe struct {
	input  *bufio.Scanner
	output io.Writer
}

func NewPipe(input io.Reader, output io.Writer) *Pipe {
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 4096), maxMessageBytes)
	return &Pipe{input: scanner, output: output}
}

func (p *Pipe) Read() (Message, error) {
	if !p.input.Scan() {
		if err := p.input.Err(); err != nil {
			return Message{}, err
		}
		return Message{}, io.EOF
	}
	var msg Message
	if err := json.Unmarshal(p.input.Bytes(), &msg); err != nil {
		return Message{}, err
	}
	if msg.ProtocolVersion != ProtocolVersion {
		return Message{}, errors.New("incompatible plugin protocol")
	}
	return msg, nil
}

func (p *Pipe) Write(msg Message, payload any) error {
	msg.ProtocolVersion = ProtocolVersion
	if payload != nil {
		var err error
		msg.Payload, err = json.Marshal(payload)
		if err != nil {
			return err
		}
	}
	var line bytes.Buffer
	if err := json.NewEncoder(&line).Encode(msg); err != nil {
		return err
	}
	if line.Len() >= maxMessageBytes {
		return errors.New("plugin message exceeds size limit")
	}
	_, err := p.output.Write(line.Bytes())
	return err
}

func (p *Pipe) Reply(request Message, payload any, err error) error {
	msg := Message{Type: "result", RequestID: request.RequestID, Status: "ok"}
	if err != nil {
		msg.Status, msg.Error = "error", err.Error()
	}
	return p.Write(msg, payload)
}

func (m Manifest) Handshake(kind string) Message {
	return Message{Type: kind, HostAPIVersion: HostAPIVersion, PluginID: m.ID, PluginVersion: m.Version}
}

func (m Manifest) Accepts(msg Message, kind string) bool {
	return msg.Type == kind && msg.HostAPIVersion == HostAPIVersion && msg.PluginID == m.ID && msg.PluginVersion == m.Version
}
