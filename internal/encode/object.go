package encode

type objectField struct {
	key   string
	value []byte
}

func appendObject(dst []byte, fields []objectField) []byte {
	content := make([]byte, 0, len(fields)*8)
	for i := len(fields) - 1; i >= 0; i-- {
		content = append(content, fields[i].value...)
		content = appendString(content, fields[i].key)
	}

	dst = append(dst, content...)
	dst = append(dst, ':')
	return appendB64(dst, int64(len(content)))
}
