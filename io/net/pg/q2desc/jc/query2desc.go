package query2desc

import (
	"context"

	"github.com/jackc/pgx/v5"
	pc "github.com/jackc/pgx/v5/pgconn"
	p2 "github.com/jackc/pgx/v5/pgxpool"
	pd "github.com/takanoriyanagitani/go-pgrow2desc"
)

type FieldDesc struct{ pc.FieldDescription }

func (d FieldDesc) Name() string      { return d.FieldDescription.Name }
func (d FieldDesc) TableOID() uint32  { return d.FieldDescription.TableOID }
func (d FieldDesc) Format() int16     { return d.FieldDescription.Format }
func (d FieldDesc) DatTypOID() uint32 { return d.FieldDescription.DataTypeOID }
func (d FieldDesc) DatTypSize() int16 { return d.FieldDescription.DataTypeSize }
func (d FieldDesc) TypMod() int32     { return d.FieldDescription.TypeModifier }

func (d FieldDesc) TableAttrNo() uint16 {
	return d.FieldDescription.TableAttributeNumber
}

func (d FieldDesc) ToDTO() pd.ColumnDescription {
	tableDesc := pd.TableDesc{
		OID:    d.FieldDescription.TableOID,
		AttrNo: d.TableAttrNo(),
	}

	dataTypeDesc := pd.DataTypeDesc{
		OID:  d.DatTypOID(),
		Size: d.DatTypSize(),
	}

	return pd.ColumnDescription{
		Name:         d.Name(),
		TableDesc:    tableDesc,
		DataTypeDesc: dataTypeDesc,
		TypeModifier: d.TypMod(),
		Format:       d.Format(),
	}
}

type PgRows struct{ pgx.Rows }

func (r PgRows) Close() error {
	r.Rows.Close()
	return r.Rows.Err()
}

func (r PgRows) Descs() []pc.FieldDescription {
	return r.Rows.FieldDescriptions()
}

func (r PgRows) ToDTO() []pd.ColumnDescription {
	var descs []pc.FieldDescription = r.Descs()
	dtos := make([]pd.ColumnDescription, 0, len(descs))

	for _, d := range descs {
		wrapper := FieldDesc{FieldDescription: d}
		dtos = append(dtos, wrapper.ToDTO())
	}

	return dtos
}

type PgPool struct{ *p2.Pool }

func (p PgPool) Close() { p.Pool.Close() }

func (p PgPool) QueryRows(ctx context.Context, sql string) (PgRows, error) {
	prows, err := p.Pool.Query(ctx, sql)
	return PgRows{Rows: prows}, err
}

func (p PgPool) ToQueryToDesc() pd.QueryToDesc {
	return func(
		ctx context.Context,
		query pd.Query,
	) (pd.ColumnDescriptions, error) {
		var sql string = string(query)
		rows, err := p.QueryRows(ctx, sql)
		if nil != err {
			return nil, err
		}

		return rows.ToDTO(), rows.Close()
	}
}
