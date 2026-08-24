// @@
// @ Author       : Eacher
// @ Date         : 2026-08-17 13:49:18
// @ LastEditTime : 2026-08-17 15:54:32
// @ LastEditors  : Eacher
// @ --------------------------------------------------------------------------------<
// @ Description  : Please edit a descrition about this file at here.
// @ --------------------------------------------------------------------------------<
// @@
package shutdown

import (
	"context"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"sync"
	"syscall"
)

var (
	ctx     context.Context
	cancel  context.CancelCauseFunc
	mutex   sync.Mutex
	signalc = make(chan os.Signal, 1)
)

func init() {
	ctx, cancel = context.WithCancelCause(context.Background())
	signal.Notify(signalc, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-signalc
		slog.Info("close for CTRL-C.")
		cancel(io.EOF)
		signal.Stop(signalc)
	}()
}

func WithCancel(parent context.Context) {
	mutex.Lock()
	defer mutex.Unlock()
	ctx, cancel = context.WithCancelCause(context.Background())
}

func Shutdown() {
	slog.Info("close for Shutdown.")
	cancel(io.EOF)
	signal.Stop(signalc)
}

func Panic(err error) {
	slog.Error("close for Panic.", "error", err)
	cancel(err)
	signal.Stop(signalc)
}

func Done() <-chan struct{} {
	return ctx.Done()
}
