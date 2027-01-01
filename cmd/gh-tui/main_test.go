package main

import (
	"bytes"
	"os"
	"testing"
)

func TestRootHelpDocumentsOfflineDemo(t *testing.T) {
	command := newRootCommand()
	var output bytes.Buffer
	command.SetOut(&output)
	command.SetArgs([]string{"--help"})
	if err := command.Execute(); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(output.Bytes(), []byte("--demo")) {
		t.Fatalf("help output does not document --demo: %s", output.String())
	}
	if !bytes.Contains(output.Bytes(), []byte("offline sample data")) {
		t.Fatalf("help output does not explain demo mode: %s", output.String())
	}
}

func TestIsTerminalRejectsPipe(t *testing.T) {
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	defer writer.Close()
	if isTerminal(reader) {
		t.Fatal("a pipe must not be treated as a terminal")
	}
}
