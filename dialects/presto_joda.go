package dialects

import (
	"strings"

	exp "github.com/maltzsama/sqlglot-go/expressions"
)

// prestoJodaTimeMapping ports Presto.JODA_TIME_MAPPING (dialects/presto.py:50-72): the Joda-Time
// patterns FORMAT_DATETIME accepts, mapped to strftime codes.
var prestoJodaTimeMapping = map[string]string{
	"yyyy": "%Y", "yy": "%y", "MMMM": "%B", "MMM": "%b", "MM": "%m", "M": "%-m",
	"dd": "%d", "DDD": "%j", "D": "%-j", "EEEE": "%A", "EEE": "%a", "a": "%p",
	"HH": "%H", "H": "%-H", "hh": "%I", "h": "%-I", "mm": "%M", "m": "%-M",
	"ss": "%S", "s": "%-S", "ss.SSS": "%S.%f_three",
}

// prestoJodaFields lists the Joda fields of a format as JODA_FIELD_RE finds them
// (parsers/presto.py:59): `ss.SSS`, or a run of one letter. Other characters are skipped.
func prestoJodaFields(format string) []string {
	var fields []string
	for i := 0; i < len(format); {
		if strings.HasPrefix(format[i:], "ss.SSS") {
			fields = append(fields, "ss.SSS")
			i += len("ss.SSS")
			continue
		}
		c := format[i]
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') {
			j := i
			for j < len(format) && format[j] == c {
				j++
			}
			fields = append(fields, format[i:j])
			i = j
			continue
		}
		i++
	}
	return fields
}

// prestoBuildFormatDatetime ports _build_format_datetime (parsers/presto.py:62-82). A literal
// format made only of mapped Joda fields becomes TimeToStr with joda=True; quoted text, a literal %
// or an unmapped field keeps FORMAT_DATETIME as an Anonymous call.
func prestoBuildFormatDatetime(args []exp.Expression) exp.Expression {
	var format exp.Expression
	if len(args) > 1 {
		format = args[1]
	}
	if len(args) != 2 || format == nil || !format.IsString() || format.Name() == "" ||
		strings.Contains(format.Name(), "'") || strings.Contains(format.Name(), "%") {
		return exp.Anonymous(exp.Args{"this": "FORMAT_DATETIME", "expressions": args})
	}
	for _, field := range prestoJodaFields(format.Name()) {
		if _, ok := prestoJodaTimeMapping[field]; !ok {
			return exp.Anonymous(exp.Args{"this": "FORMAT_DATETIME", "expressions": args})
		}
	}
	converted, _ := FormatTime(format.Name(), prestoJodaTimeMapping)
	return exp.TimeToStr(exp.Args{
		"this":   args[0],
		"format": exp.LiteralString(converted),
		"joda":   true,
	})
}

// PrestoJodaInverseMapping ports Presto.INVERSE_JODA_TIME_MAPPING (dialects/presto.py:74): the
// strftime codes back to Joda patterns, used when TimeToStr renders FORMAT_DATETIME.
func PrestoJodaInverseMapping() map[string]string {
	inverse := make(map[string]string, len(prestoJodaTimeMapping))
	for joda, strf := range prestoJodaTimeMapping {
		inverse[strf] = joda
	}
	return inverse
}
