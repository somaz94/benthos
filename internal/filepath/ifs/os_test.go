// Copyright 2025 Redpanda Data, Inc.

package ifs

import (
	"errors"
	"io/fs"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/require"
)

type testFS struct {
	fstest.MapFS
}

func (t testFS) MkdirAll(path string, perm fs.FileMode) error {
	return errors.New("not implemented")
}

func (t testFS) OpenFile(name string, flag int, perm fs.FileMode) (fs.File, error) {
	return nil, errors.New("not implemented")
}

func (t testFS) Remove(name string) error {
	return errors.New("not implemented")
}

type closeTrackingFS struct {
	fs.FS
	closed bool
}

func (c *closeTrackingFS) Open(name string) (fs.File, error) {
	f, err := c.FS.Open(name)
	return &closeTrackingFile{File: f, closed: &c.closed}, err
}

type closeTrackingFile struct {
	fs.File
	closed *bool
}

func (c *closeTrackingFile) Close() error {
	*c.closed = true
	return c.File.Close()
}

func TestReadFileCloses(t *testing.T) {
	f := &closeTrackingFS{FS: fstest.MapFS{"foo.txt": {Data: []byte("hello world")}}}

	data, err := ReadFile(f, "foo.txt")
	require.NoError(t, err)
	require.Equal(t, "hello world", string(data))
	require.True(t, f.closed)
}

func TestOSAccess(t *testing.T) {
	var fs FS = testFS{}

	require.False(t, IsOS(fs))

	fs = OS()

	require.True(t, IsOS(fs))
}
