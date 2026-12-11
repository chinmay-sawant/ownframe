package atspi

func decodeRequestNameBody(body []byte) (string, uint32, error) {
	d := dbusDecoder{body: body}

	name, err := d.stringVal()
	if err != nil {
		return "", 0, err
	}

	flags, err := d.uint32Val()
	if err != nil {
		return name, 0, nil
	}

	return name, flags, nil
}

func encodeEmbedBody(name, rootPath string) []byte {
	var e dbusEncoder
	e.stringVal(name)
	e.stringVal(rootPath)

	return e.bytes()
}

func decodeEmbedBody(body []byte) (string, string, error) {
	d := dbusDecoder{body: body}

	name, err := d.stringVal()
	if err != nil {
		return "", "", err
	}

	root, err := d.stringVal()

	return name, root, err
}
