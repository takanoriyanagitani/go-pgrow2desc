package d2json2wtr

import (
	"context"
	"encoding/json"
	"io"

	pd "github.com/takanoriyanagitani/go-pgrow2desc"
)

type Encoder struct{ *json.Encoder }

func (e Encoder) WriteDesc(cdesc pd.ColumnDescription) error {
	return e.Encoder.Encode(cdesc)
}

func (e Encoder) ToColDescWriter() pd.ColDescWriter {
	return func(ctx context.Context, cdescs pd.ColumnDescriptions) error {
		for _, cdesc := range cdescs {
			select {
			case <-ctx.Done():
				return ctx.Err()
			default:
			}

			err := e.WriteDesc(cdesc)
			if nil != err {
				return err
			}
		}

		return nil
	}
}

func WriterToCdWriter(wtr io.Writer) pd.ColDescWriter {
	return Encoder{Encoder: json.NewEncoder(wtr)}.
		ToColDescWriter()
}
