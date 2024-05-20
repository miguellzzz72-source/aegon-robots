//go:build linux

package genericlinux

import (
	"context"
	"sync"

	"github.com/pkg/errors"
	"go.aegonrobots.com/utils"

	"go.aegonrobots.com/rdk/components/board"
	"go.aegonrobots.com/rdk/components/board/pinwrappers"
	"go.aegonrobots.com/rdk/grpc"
)

type wrappedAnalogReader struct {
	mu         sync.RWMutex
	chipSelect string
	reader     *pinwrappers.AnalogSmoother
}

func newWrappedAnalogReader(ctx context.Context, chipSelect string, reader *pinwrappers.AnalogSmoother) *wrappedAnalogReader {
	var wrapped wrappedAnalogReader
	wrapped.reset(ctx, chipSelect, reader)
	return &wrapped
}

func (a *wrappedAnalogReader) Read(ctx context.Context, extra map[string]interface{}) (board.AnalogValue, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.reader == nil {
		return board.AnalogValue{}, errors.New("closed")
	}
	return a.reader.Read(ctx, extra)
}

func (a *wrappedAnalogReader) Close(ctx context.Context) error {
	return a.reader.Close(ctx)
}

func (a *wrappedAnalogReader) reset(ctx context.Context, chipSelect string, reader *pinwrappers.AnalogSmoother) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.reader != nil {
		utils.UncheckedError(a.reader.Close(ctx))
	}
	a.reader = reader
	a.chipSelect = chipSelect
}

func (a *wrappedAnalogReader) Write(ctx context.Context, value int, extra map[string]interface{}) error {
	return grpc.UnimplementedError
}
