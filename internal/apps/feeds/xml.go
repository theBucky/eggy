package feeds

import (
	"bytes"
	"encoding/xml"
	"io"

	"golang.org/x/text/encoding/htmlindex"
)

// qualified leaves the prefix in each name. Like Sparkle, it matches `sparkle:` by name, since some
// feeds bind it to the wrong namespace.
type qualified struct {
	decoder *xml.Decoder
}

func (q qualified) Token() (xml.Token, error) {
	token, err := q.decoder.RawToken()

	switch token := token.(type) {
	case xml.StartElement:
		token.Name = qualify(token.Name)

		for index := range token.Attr {
			token.Attr[index].Name = qualify(token.Attr[index].Name)
		}

		return token, err
	case xml.EndElement:
		token.Name = qualify(token.Name)

		return token, err
	default:
		return token, err
	}
}

func qualify(name xml.Name) xml.Name {
	if name.Space == "" {
		return name
	}

	return xml.Name{Local: name.Space + ":" + name.Local}
}

func parseXML(data []byte, document any) error {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	decoder.CharsetReader = func(label string, input io.Reader) (io.Reader, error) {
		charset, err := htmlindex.Get(label)
		if err != nil {
			return nil, err
		}

		return charset.NewDecoder().Reader(input), nil
	}

	if xml.NewTokenDecoder(qualified{decoder}).Decode(document) != nil {
		return errMalformed
	}

	return nil
}
