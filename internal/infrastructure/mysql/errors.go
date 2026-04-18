package mysql

import (
	"database/sql"
	"errors"

	"github.com/go-sql-driver/mysql"
)

func IsDuplicatedEntry(err error) bool {
	var mysqlErr *mysql.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == 1062
}

func checkRowsAffected(result sql.Result, errNotFound error) error {
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return errNotFound
	}
	return nil
}
