package modeladapter

import (
	"errors"
	"io"
	"os"
)

type workerOutput struct {
	reader, writer *os.File
	done           chan struct{}
	data           []byte
	err            error
}

func openWorkerOutput() (*workerOutput, error) {
	reader, writer, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	o := &workerOutput{reader: reader, writer: writer, done: make(chan struct{})}
	go func() {
		o.data, o.err = io.ReadAll(reader)
		close(o.done)
	}()
	return o, nil
}

func (o *workerOutput) closeWriter() error {
	if o.writer == nil {
		return nil
	}
	err := o.writer.Close()
	o.writer = nil
	return err
}

func (o *workerOutput) close() error {
	err := errors.Join(o.closeWriter(), o.reader.Close())
	<-o.done
	return err
}

type workerCapture struct {
	stdin          *os.File
	stdout, stderr *workerOutput
}

func openWorkerCapture() (*workerCapture, error) {
	stdin, err := os.Open(os.DevNull)
	if err != nil {
		return nil, err
	}
	stdout, err := openWorkerOutput()
	if err != nil {
		return nil, errors.Join(err, stdin.Close())
	}
	stderr, err := openWorkerOutput()
	if err != nil {
		return nil, errors.Join(err, stdin.Close(), stdout.close())
	}
	return &workerCapture{stdin: stdin, stdout: stdout, stderr: stderr}, nil
}

func (c *workerCapture) close() error {
	return errors.Join(c.stdin.Close(), c.stdout.close(), c.stderr.close())
}

func (c *workerCapture) finish() ([]byte, []byte, error) {
	<-c.stdout.done
	<-c.stderr.done
	return c.stdout.data, c.stderr.data, errors.Join(c.stdout.err, c.stderr.err)
}
