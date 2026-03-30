package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"regexp"
	"time"

	"github.com/aymanbagabas/go-pty"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx context.Context
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	go func() {
		for {
			handleTimer(a.ctx)
			<-time.After(1 * time.Second)
		}
	}()
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}

func handleTimer(ctx context.Context) {
	outputString := fmt.Sprintf("%s:\n", time.Now().Format("15:04:05"))
	ansiOutputString, err := getAnsiOutput()
	if err != nil {
		fmt.Printf("failed to get ANSI output: %s\n", err)
		return
	}
	outputString += ansiOutputString

	re := regexp.MustCompile(`\x1b\][^\x07]*\x07`)
	clean := re.ReplaceAll([]byte(outputString), []byte{})

	runtime.EventsEmit(ctx, "current_time", string(clean))
}

func getAnsiOutput() (string, error) {
	pty, err := pty.New()
	if err != nil {
		return "", fmt.Errorf("failed to open pty: %w", err)
	}

	// defer pty.Close()

	c := pty.Command("C:\\Users\\bamch\\source\\repos\\ConsoleApp2\\ConsoleApp2\\bin\\Release\\net10.0\\publish\\win-x64\\ConsoleApp2.exe")
	if err := c.Start(); err != nil {
		return "", fmt.Errorf("failed to start: %w", err)
	}

	var buf bytes.Buffer

	done := make(chan struct{})

	go func() {
		io.Copy(&buf, pty)
		close(done)
	}()

	// プロセス終了待ち
	c.Wait()

	time.Sleep(100 * time.Millisecond)

	// ここが重要：EOFを発生させる
	pty.Close()

	<-done

	// バイト列として扱える
	data := buf.Bytes()
	data = append(data, []byte("\x1b[0m")...)

	return string(data), nil
}
