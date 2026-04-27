package retriever

import (
	"fmt"

	"github.com/team/team-know/internal/model"
)

type sqlBuilder struct {
	sql    string
	args   []any
	argIdx int
}

func newSQLBuilder(baseSql string, args []any, argIdx int) *sqlBuilder {
	return &sqlBuilder{sql: baseSql, args: args, argIdx: argIdx}
}

func (b *sqlBuilder) appendScopeFilter(query model.SearchQuery) {
	if query.Type != "" {
		b.sql += ` AND type = $` + itoa(b.argIdx)
		b.args = append(b.args, query.Type)
		b.argIdx++
	}

	switch query.Scope {
	case "repo":
		b.sql += ` AND repo_url = $` + itoa(b.argIdx) + ` AND scope = 'repo'`
		b.args = append(b.args, query.RepoURL)
		b.argIdx++
	case "domain":
		b.sql += ` AND scope = 'domain'`
		if query.RepoURL != "" {
			b.sql += ` AND domain = (SELECT domain FROM repos WHERE url = $` + itoa(b.argIdx) + `)`
			b.args = append(b.args, query.RepoURL)
			b.argIdx++
		}
	case "global":
		b.sql += ` AND scope = 'global'`
	default:
		if query.RepoURL != "" {
			b.sql += ` AND (repo_url = $` + itoa(b.argIdx) + ` OR scope = 'domain' OR scope = 'global')`
			b.args = append(b.args, query.RepoURL)
			b.argIdx++
		}
	}
}

func (b *sqlBuilder) appendOrderLimit(orderClause string) {
	b.sql += ` ORDER BY ` + orderClause + ` LIMIT $` + itoa(b.argIdx)
}

func (b *sqlBuilder) addArg(v any) {
	b.args = append(b.args, v)
	b.argIdx++
}

func itoa(i int) string {
	return fmt.Sprintf("%d", i)
}
