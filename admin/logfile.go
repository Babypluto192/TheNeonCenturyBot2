package admin

import (
	"bytes"
	"os"
	"strings"
)

func ReadTailLines(path string, maxLines int) ([]string, int64, error) {
	if maxLines <= 0 {
		maxLines = 300
	}

	f, err := os.Open(path)
	if err != nil {
		return nil, 0, err
	}
	defer f.Close()

	stat, err := f.Stat()
	if err != nil {
		return nil, 0, err
	}
	size := stat.Size()
	if size == 0 {
		return []string{}, 0, nil
	}

	const chunkSize = 32 * 1024
	var chunks [][]byte
	offset := size
	newlines := 0

	for offset > 0 && newlines <= maxLines {
		readSize := int64(chunkSize)
		if offset < readSize {
			readSize = offset
		}
		offset -= readSize

		buf := make([]byte, readSize)
		if _, err := f.ReadAt(buf, offset); err != nil {
			return nil, size, err
		}
		newlines += bytes.Count(buf, []byte{'\n'})
		chunks = append(chunks, buf)
	}

	for i, j := 0, len(chunks)-1; i < j; i, j = i+1, j-1 {
		chunks[i], chunks[j] = chunks[j], chunks[i]
	}

	content := strings.ReplaceAll(string(bytes.Join(chunks, nil)), "\r\n", "\n")
	lines := strings.Split(strings.TrimRight(content, "\n"), "\n")

	if len(lines) > maxLines {
		lines = lines[len(lines)-maxLines:]
	}
	return lines, size, nil
}
