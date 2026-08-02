package pgrow2desc

import (
	"context"
	"io"
	"strings"
)

type Name = string

type TableDesc struct {
	OID    uint32 `json:"oid"`
	AttrNo uint16 `json:"attr_no"`
}

type DataTypeDesc struct {
	OID  uint32 `json:"oid"`
	Size int16  `json:"size"`
}

type TypeModifier = int32
type Format = int16

type ColumnDescription struct {
	Name         `json:"name"`
	TableDesc    `json:"table_desc"`
	DataTypeDesc `json:"type_desc"`
	TypeModifier `json:"type_mod"`
	Format       `json:"format"`
}

type ColumnDescriptions []ColumnDescription

type Query string

type QueryToDesc func(context.Context, Query) (ColumnDescriptions, error)

type ColDescWriter func(context.Context, ColumnDescriptions) error

func (q QueryToDesc) SQLToWriter(
	ctx context.Context,
	query Query,
	wtr ColDescWriter,
) error {
	cdesc, err := q(ctx, query)
	if nil != err {
		return err
	}

	return wtr(ctx, cdesc)
}

type QuerySource func(context.Context) (Query, error)

func (s QuerySource) DescToWriter(
	ctx context.Context,
	q2d QueryToDesc,
	wtr ColDescWriter,
) error {
	query, err := s(ctx)
	if nil != err {
		return err
	}
	return q2d.SQLToWriter(ctx, query, wtr)
}

type QuerySrcIO struct{ io.Reader }

func (q QuerySrcIO) ToQuerySource(limit int64) QuerySource {
	return func(_ context.Context) (Query, error) {
		var buf strings.Builder
		lmtd := &io.LimitedReader{R: q.Reader, N: limit}
		_, err := io.Copy(&buf, lmtd)
		return Query(buf.String()), err
	}
}
