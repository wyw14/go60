package multipart

func Split(data []byte, size int) [][]byte {
	out := [][]byte{}
	for len(data) >= size {
		out = append(out, append([]byte(nil), data[:size]...))
		data = data[size:]
	}
	if len(data) > 0 {
		out = append(out, append([]byte(nil), data...))
	}
	return out
}
