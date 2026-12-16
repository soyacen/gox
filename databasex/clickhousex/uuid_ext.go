package clickhousex

import "fmt"

func (src UUID) clickHouseLiteral() (string, error) {
	if !src.Valid {
		return "NULL", nil
	}
	return quoteLiteral(src.UUID.String()), nil
}

func (src UUID) keyString() string {
	if !src.Valid {
		return "null"
	}
	return src.UUID.String()
}

func (src UUID) Format(state fmt.State, verb rune) {
	switch verb {
	case 's', 'v', 'q':
		_, _ = state.Write([]byte(src.String()))
	}
}
