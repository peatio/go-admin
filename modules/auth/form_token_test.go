//go:build cgo
// +build cgo

package auth

import (
	"database/sql"
	"testing"

	"github.com/GoAdminGroup/go-admin/modules/db"
	_ "github.com/GoAdminGroup/go-admin/modules/db/drivers/sqlite"
	"github.com/stretchr/testify/require"
)

func TestFormTokenHasOneConsumerAcrossServices(t *testing.T) {
	pool, err := sql.Open("sqlite3", ":memory:")
	require.NoError(t, err)
	defer pool.Close()
	pool.SetMaxOpenConns(1)
	_, err = pool.Exec("CREATE TABLE goadmin_session (sid TEXT, `values` TEXT)")
	require.NoError(t, err)

	conn := db.GetSqliteDB()
	conn.DbList["default"] = pool
	_, first := InitCSRFTokenSrv(conn)
	_, second := InitCSRFTokenSrv(conn)
	token := GetTokenService(first).AddToken()
	require.NotEmpty(t, token)
	start := make(chan struct{})
	results := make(chan bool, 2)
	consumer := GetTokenService(second)
	for i := 0; i < 2; i++ {
		go func() {
			<-start
			results <- consumer.CheckToken(token)
		}()
	}
	close(start)
	require.NotEqual(t, <-results, <-results)
	require.False(t, GetTokenService(first).CheckToken(token))
}
