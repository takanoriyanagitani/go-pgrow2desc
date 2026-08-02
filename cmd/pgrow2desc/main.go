package main

import (
	"bufio"
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"strconv"

	p2 "github.com/jackc/pgx/v5/pgxpool"
	pd "github.com/takanoriyanagitani/go-pgrow2desc"
	sj "github.com/takanoriyanagitani/go-pgrow2desc/desc/wtr/std/json"
	qj "github.com/takanoriyanagitani/go-pgrow2desc/io/net/pg/q2desc/jc"
)

var rdr io.Reader = os.Stdin
var qsrc pd.QuerySrcIO = pd.QuerySrcIO{Reader: rdr}

var sqsizmax string = os.Getenv("ENV_QUERY_SIZE_MAX")

func sub(ctx context.Context) error {
	slog.Info("setting up", "ENV_QUERY_SIZE_MAX", sqsizmax)

	pgpool, err := p2.New(ctx, "")
	if nil != err {
		return err
	}
	qjp := qj.PgPool{Pool: pgpool}
	defer qjp.Close()

	var q2d pd.QueryToDesc = qjp.ToQueryToDesc()

	iqsizmax, err := strconv.Atoi(sqsizmax)
	if nil != err {
		return err
	}

	slog.Info("initialized", "query size max", iqsizmax)

	var qsource pd.QuerySource = qsrc.ToQuerySource(int64(iqsizmax))

	var bwtr *bufio.Writer = bufio.NewWriter(os.Stdout)
	var cwtr pd.ColDescWriter = sj.WriterToCdWriter(bwtr)
	return errors.Join(
		qsource.DescToWriter(
			ctx,
			q2d,
			cwtr,
		),
		bwtr.Flush(),
	)
}

func main() {
	err := sub(context.Background())
	if nil != err {
		slog.Error("error got", "err", err)
	}
}
