/*
Copyright 2019 The Vitess Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package mysql

import (
	"bufio"
	"bytes"
	"io"
	"testing"
)

// Exercise the upload reader in memory, independently of a listener or SQL handler.
func TestLoadInfileTermination(t *testing.T) {
	for _, tc := range []struct {
		name    string
		packets []string
		trim    int
		want    string
		wantErr error
	}{
		{"empty", []string{""}, 0, "", nil},
		{"complete", []string{"abc", ""}, 0, "abc", nil},
		{"before first packet", nil, 0, "", io.ErrUnexpectedEOF},
		{"between packets", []string{"abc"}, 0, "abc", io.ErrUnexpectedEOF},
		{"incomplete body", []string{"abc", "def"}, 1, "abc", io.ErrUnexpectedEOF},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var input bytes.Buffer
			encoder := &Conn{sequence: 1, bufferedWriter: bufio.NewWriter(&input)}
			for _, packet := range tc.packets {
				if err := encoder.writePacket([]byte(packet)); err != nil {
					t.Fatal(err)
				}
			}
			if err := encoder.bufferedWriter.Flush(); err != nil {
				t.Fatal(err)
			}
			input.Truncate(input.Len() - tc.trim)
			conn := &Conn{bufferedReader: bufio.NewReader(&input), bufferedWriter: bufio.NewWriterSize(io.Discard, DefaultConnBufferSize)}
			reader, err := conn.LoadInfile("test")
			if err != nil {
				t.Fatal(err)
			}
			defer reader.Close()
			data, err := io.ReadAll(reader)
			if string(data) != tc.want {
				t.Errorf("read %q, want %q", data, tc.want)
			}
			if tc.trim > 0 {
				// Packet body reads wrap their error with framing context.
				if err == nil || err == io.EOF {
					t.Errorf("incomplete body returned %v", err)
				}
			} else if err != tc.wantErr {
				t.Errorf("read error = %v, want %v", err, tc.wantErr)
			}
		})
	}
}
