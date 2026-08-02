#!/bin/bash

bin="./cmd/pgrow2desc/pgrow2desc"

export ENV_QUERY_SIZE_MAX=1048576

export PGUSER=postgres
export PGHOST=127.0.0.1
export PGPORT=54831

export PGDATABASE=postgres

echo "
	SELECT
		1::SMALLINT col1,
		2::INTEGER col2,
		3::BIGINT col3,
		4.125::REAL col4,
		5.125::DOUBLE PRECISION col5,
		'6,0'::TEXT col6,
		CONVERT_TO('77', 'UTF8')::BYTEA col7,
		CLOCK_TIMESTAMP()::TIMESTAMP WITH TIME ZONE col8wtz,
		CLOCK_TIMESTAMP()::TIMESTAMP WITHOUT TIME ZONE col8ntz,
		'[]'::JSON col9,
		'[]'::JSONB cola,
		'{1,2,3}'::SMALLINT[] colb,
		'{1,2,3}'::INTEGER[] colb,
		'{1,2,3}'::BIGINT[] cold,
		'{1,2,3}'::REAL[] cole,
		'{1,2,3}'::DOUBLE PRECISION[] colf,
		'{1,2,3}'::TEXT[] colg,
		'{1,2,3}'::BYTEA[] colh,
		'{t,f}'::BOOL[] coli,
		'FALSE'::BOOL colj,
		'2026-07-31'::DATE colk,
		'{2026-07-01,2026-07-02}'::DATE[] coll,
		'cafef00d-beef-face-01dc-864299792458'::UUID
" |
	"${bin}" |
	jq -c
