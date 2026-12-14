package database

import (
	"fmt"
	"strconv"
	"strings"
	"wwfc/filter"

	"github.com/jackc/pgconn"
)

type expression struct {
	ast   *filter.TreeNode
	query string
	conn  *pgconn.PgConn
}

func createSqlFilter(conn *pgconn.PgConn, basenode *filter.TreeNode) (value string, err error) {
	defer func() {
		if str := recover(); str != nil {
			value = ""
			err = fmt.Errorf("%v", str)
		}
	}()

	e := &expression{basenode, "", conn}
	e.filterAppendRoot(basenode)
	return "(" + e.query + ")", nil
}

func (e *expression) filterAppendRoot(basenode *filter.TreeNode) {
	for _, node := range basenode.Items() {
		switch node.Value.Category() {
		case filter.CatFunction:
			e.filterSwitchFunction(node)
			return

		case filter.CatValue:
			e.filterAppendNode(node)
			return

		case filter.CatOther:
			e.filterSwitchOther(node)
			return
		}
	}
	panic("eval failed")
}

func (e *expression) filterSwitchOther(node *filter.TreeNode) {
	switch v1 := node.Value.(type) {
	case *filter.GroupToken:
		if v1.GroupType == "()" {
			e.filterAppendRoot(node)
			return
		}
	}
	panic("invalid node " + node.String())
}

func (e *expression) filterSwitchFunction(node *filter.TreeNode) {
	switch v := node.Value.(type) {
	case *filter.OperatorToken:
		e.filterSwitchOperator(node, v)
	case *filter.FuncToken:
		switch strings.ToLower(v.Name) {
		case "substring":
			e.filterAppendFuncSubstring(v)
		case "power":
			e.filterAppendFuncPower(v)
		default:
			panic("function not supported: " + v.Name)
		}
	default:
		panic("unexpected function type: " + node.String())
	}
}

func (e *expression) filterSwitchOperator(node *filter.TreeNode, val1 *filter.OperatorToken) {
	switch strings.ToLower(val1.Operator) {
	case "=", "!=":
		e.filterAppendOperator(strings.ToLower(val1.Operator), node.Items())

	case ">", "<", ">=", "<=", "+", "-", "*", "&", "|", "^", "<<", ">>":
		e.filterAppendMathOperator(strings.ToLower(val1.Operator), node.Items())

	// Integer division and modulo; a zero divisor yields NULL (no match) instead of failing the whole query.
	// Style Savvy pages its shop list with "(recordid - 1) % 500000 / 10 = N".
	case "/", "%":
		e.filterAppendDivOperator(val1.Operator, node.Items())

	case "like":
		e.filterAppendLike(node.Items())

	case "and":
		e.filterAppendAnd(node.Items())
	case "or":
		e.filterAppendOr(node.Items())

	default:
		panic("operator not supported: " + val1.Operator)
	}
}

func (e *expression) filterAppendNode(node *filter.TreeNode) {
	switch v := node.Value.(type) {
	case *filter.NumberToken:
		e.query += "'" + strconv.FormatInt(v.Value, 10) + "'"
	case *filter.IdentityToken:
		e.filterAppendQueryValue(v)
	case *filter.OperatorToken, *filter.FuncToken:
		e.filterSwitchFunction(node)
	case *filter.GroupToken:
		if v.GroupType == "()" {
			e.query += "("
			e.filterAppendRoot(node)
			e.query += ")"
			return
		}
		panic("unexpected grouping type '" + v.GroupType + "': " + node.String())
	case *filter.TextToken:
		e.query += "(" + e.filterPushArg(v.Text) + ")::varchar"

	default:
		panic("unexpected value: " + node.String())
	}
}

func (e *expression) filterAppendAnd(args []*filter.TreeNode) {
	e.filterAppendJoined(" AND ", args)
}

func (e *expression) filterAppendOr(args []*filter.TreeNode) {
	e.filterAppendJoined(" OR ", args)
}

// Chains like "(a) or (b) or (c)" arrive as one node with every operand, not nested pairs.
func (e *expression) filterAppendJoined(op string, args []*filter.TreeNode) {
	if len(args) < 2 {
		panic("operator missing arguments")
	}

	e.query += "( "
	for i, arg := range args {
		if i > 0 {
			e.query += op
		}
		e.filterAppendNode(arg)
	}
	e.query += " )"
}

func (e *expression) filterAppendOperator(operator string, args []*filter.TreeNode) {
	cnt := len(args)
	if cnt != 2 {
		panic("operator requires exactly 2 arguments")
	}
	e.query += "( "
	e.filterAppendNode(args[0])
	e.query += " " + operator + " "
	e.filterAppendNode(args[1])
	e.query += " )"
}

// SQL LIKE is case-insensitive in the GameSpy backend, so use ILIKE.
func (e *expression) filterAppendLike(args []*filter.TreeNode) {
	if len(args) != 2 {
		panic("operator requires exactly 2 arguments")
	}
	e.query += "( ("
	e.filterAppendNode(args[0])
	e.query += ")::varchar ILIKE ("
	e.filterAppendNode(args[1])
	e.query += ")::varchar )"
}

func (e *expression) filterAppendMathOperator(operator string, args []*filter.TreeNode) {
	cnt := len(args)
	if cnt != 2 {
		panic("operator requires exactly 2 arguments")
	}
	e.query += "( ("
	e.filterAppendMathArg(args[0])
	e.query += ")::bigint " + operator + " ("
	e.filterAppendMathArg(args[1])
	e.query += ")::bigint )"
}

func (e *expression) filterAppendDivOperator(operator string, args []*filter.TreeNode) {
	if len(args) != 2 {
		panic("operator requires exactly 2 arguments")
	}
	e.query += "( ("
	e.filterAppendMathArg(args[0])
	e.query += ")::bigint " + operator + " NULLIF(("
	e.filterAppendMathArg(args[1])
	e.query += ")::bigint, 0) )"
}

// A SUBSTRING operand is a byte of a bitmap string ("SUBSTRING(country, 5, 1) & 32"), so use its
// character code rather than parsing it as a number.
func (e *expression) filterAppendMathArg(node *filter.TreeNode) {
	if f, ok := node.Value.(*filter.FuncToken); ok && strings.EqualFold(f.Name, "substring") {
		e.query += "ascii("
		e.filterAppendNode(node)
		e.query += ")"
		return
	}
	e.filterAppendNode(node)
}

func (e *expression) filterAppendFuncSubstring(token *filter.FuncToken) {
	if len(token.Arguments) != 3 {
		panic("substring requires exactly 3 arguments")
	}

	e.query += "SUBSTRING( "
	e.filterAppendRoot(token.Arguments[0])
	e.query += ", ("
	e.filterAppendRoot(token.Arguments[1])
	e.query += ")::integer, ("
	e.filterAppendRoot(token.Arguments[2])
	e.query += ")::integer )"
}

// POWER(base, exp), used by Mini-Land Mayhem for region bitmasks: "POWER(2, region - 1) & 7 != 0".
func (e *expression) filterAppendFuncPower(token *filter.FuncToken) {
	if len(token.Arguments) != 2 {
		panic("power requires exactly 2 arguments")
	}

	e.query += "POWER( ("
	e.filterAppendRoot(token.Arguments[0])
	e.query += ")::bigint, ("
	e.filterAppendRoot(token.Arguments[1])
	e.query += ")::bigint )::bigint"
}

// Get a value from the record
func (e *expression) filterAppendQueryValue(token *filter.IdentityToken) {
	if token.Name == "ownerid" {
		e.query += "(owner_id)"
		return
	}
	if token.Name == "recordid" {
		e.query += "(record_id)"
		return
	}
	if token.Name == "gameid" {
		e.query += "(game_id)"
		return
	}
	if token.Name == "tableid" {
		e.query += "(table_id)"
		return
	}

	// Field names are case-insensitive (Guinness World Records stores "Country" and filters on "country"); the exact name wins.
	name := e.filterPushArg(token.Name)
	e.query += "COALESCE(fields->" + name + "->>'value', (SELECT f.v->>'value' FROM jsonb_each(fields) f(k, v) WHERE lower(f.k) = lower(" + name + ") LIMIT 1), '0')"
}

func (e *expression) filterPushArg(arg string) string {
	// This is scary!!!
	if e.conn == nil {
		return `'` + strings.ReplaceAll(arg, "'", "''") + `'`
	}

	str, err := e.conn.EscapeString(arg)
	if err != nil {
		panic(err)
	}
	return `'` + str + `'`
}
