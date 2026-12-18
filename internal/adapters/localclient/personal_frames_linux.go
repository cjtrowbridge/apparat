// Carry a bounded personal response in ordered authenticated frames.
// Sequence numbers and the fresh command challenge prevent splicing.
package localclient

import (
	"bytes"
	"encoding/json"
	"io"
	"strconv"
)

const personalLimit = 4 << 20

type segment struct {
	Final bool
	Data  []byte
}

func (e Endpoint) writePersonal(w io.Writer, h greeting, direction string, v any) error {
	raw, err := json.Marshal(v)
	if err != nil || len(raw) > personalLimit {
		return ErrFrame
	}
	for index := 0; len(raw) > 0; index++ {
		n := min(len(raw), 8192)
		err = e.write(w, direction+"/"+strconv.Itoa(index), h.Nonce[:], segment{Data: raw[:n], Final: n == len(raw)})
		if err != nil {
			return err
		}
		raw = raw[n:]
	}
	return nil
}

func (e Endpoint) readPersonal(r io.Reader, h greeting, direction string, out any) error {
	var data []byte
	for index := 0; index < personalLimit/8192; index++ {
		var item segment
		err := e.read(r, direction+"/"+strconv.Itoa(index), h.Nonce[:], &item)
		if err != nil || len(item.Data) > 8192 || len(item.Data) == 0 || !item.Final && len(item.Data) != 8192 {
			return ErrFrame
		}
		data = append(data, item.Data...)
		if item.Final {
			d := json.NewDecoder(bytes.NewReader(data))
			d.DisallowUnknownFields()
			err = d.Decode(out)
			if err != nil || d.Decode(new(any)) != io.EOF {
				return ErrFrame
			}
			return nil
		}
	}
	return ErrFrame
}
