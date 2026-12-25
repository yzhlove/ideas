package docker

import (
	"context"
	"io"
	"strconv"
	"time"

	"github.com/moby/moby/api/pkg/stdcopy"
	"github.com/moby/moby/client"

	"github.com/yzhlove/ideas/compiletest/cube01/runtime"
)

func (d *DockerRuntime) Log(ctx context.Context, id string, opts runtime.LogOptions) (io.ReadCloser, error) {
	options, err := logOptions(opts)
	if err != nil {
		return nil, err
	}
	checkCtx, stop := context.WithTimeout(ctx, d.config.LogTimeout)
	c, err := d.inspect(checkCtx, id)
	stop()
	if err != nil {
		return nil, err
	}

	var cancel context.CancelFunc
	if opts.Follow {
		ctx, cancel = context.WithCancel(ctx)
	} else {
		ctx, cancel = context.WithTimeout(ctx, d.config.LogTimeout)
	}
	source, err := d.client.ContainerLogs(ctx, c.ID, options)
	if err != nil {
		cancel()
		return nil, containerError(err)
	}

	reader, writer := io.Pipe()
	// 取消时同时解除对引擎的读取和对慢消费者的写入。
	unblock := context.AfterFunc(ctx, func() { writer.CloseWithError(ctx.Err()) })
	go func() {
		defer cancel()
		defer unblock()
		defer source.Close()
		var err error
		if c.Config.Tty {
			_, err = io.Copy(writer, source)
		} else {
			_, err = stdcopy.StdCopy(writer, writer, source)
		}
		writer.CloseWithError(err)
	}()
	return &logStream{PipeReader: reader, cancel: cancel}, nil
}

func (s *logStream) Close() error {
	s.cancel()
	return s.PipeReader.Close()
}

func logOptions(opts runtime.LogOptions) (client.ContainerLogsOptions, error) {
	result := client.ContainerLogsOptions{
		ShowStdout: opts.Stdout || !opts.Stderr,
		ShowStderr: opts.Stderr || !opts.Stdout,
		Timestamps: opts.Timestamps,
		Follow:     opts.Follow,
	}
	if opts.Tail != nil {
		if *opts.Tail < 0 {
			return result, ErrInvalidTail
		}
		result.Tail = strconv.Itoa(*opts.Tail)
	}
	if !opts.Since.IsZero() {
		result.Since = opts.Since.UTC().Format(time.RFC3339Nano)
	}
	if !opts.Until.IsZero() {
		result.Until = opts.Until.UTC().Format(time.RFC3339Nano)
	}
	return result, nil
}
