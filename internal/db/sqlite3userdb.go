//go:build cgo
// +build cgo

package db

import (
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	sqlite "github.com/go-llsqlite/crawshaw"
	"github.com/go-llsqlite/crawshaw/sqlitex"
)

type Sqlite3UserDb struct {
	Db *sqlite.Conn
	mu sync.Mutex
}

func (db *Sqlite3UserDb) Open(fp string) {
	var err error
	db.Db, err = sqlite.OpenConn(fp, 0)
	if err != nil {
		DbL.Fatalln(err)
	}

	err = sqlitex.ExecScript(db.Db, `create table if not exists userdb (username text unique,password text,token text unique,usertype integer,createdat text);`)

	if err != nil {
		DbL.Fatalln(err)
	}
}

func (db *Sqlite3UserDb) Close() error {
	db.mu.Lock()
	defer db.mu.Unlock()
	return db.Db.Close()
}

func (db *Sqlite3UserDb) Add(Username string, Password string, UserType int) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("uuid error") // uuid may panic
		}
	}()
	if len(Username) <= 5 || !IsValidPasswordLength(Password) {
		return fmt.Errorf("username or password size too small")
	}
	bytes, err := bcrypt.GenerateFromPassword([]byte(Password), 10)
	if err != nil {
		return
	}
	db.mu.Lock()
	defer db.mu.Unlock()
	err = sqlitex.Exec(db.Db, `insert into userdb (username,password,token,usertype,createdat) values (?,?,?,?,?);`, nil, Username, string(bytes), uuid.New().String(), UserType, time.Now().Format(time.RFC3339))
	return
}

func (db *Sqlite3UserDb) Delete(Username string) (err error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	err = sqlitex.Exec(db.Db, `delete from userdb where username=?;`, nil, Username)
	return
}

func (db *Sqlite3UserDb) UpdatePw(Username string, Password string) (err error) {
	if !IsValidPasswordLength(Password) {
		return fmt.Errorf("username or password size too small")
	}
	bytes, err := bcrypt.GenerateFromPassword([]byte(Password), 10)
	if err != nil {
		return
	}
	db.mu.Lock()
	defer db.mu.Unlock()
	err = sqlitex.Exec(db.Db, `update userdb set password=?, token=? where username=?;`, nil, string(bytes), uuid.New().String(), Username)
	return
}

func (db *Sqlite3UserDb) ChangeType(Username string, Type string) (err error) {
	if len(Username) == 0 {
		return fmt.Errorf("empty username")
	}
	var ut int
	if Type == "admin" {
		ut = 1
	} else if Type == "user" {
		ut = 0
	} else if Type == "disabled" {
		ut = -1
	} else {
		return fmt.Errorf("unknown type")
	}
	db.mu.Lock()
	defer db.mu.Unlock()
	err = sqlitex.Exec(db.Db, `update userdb set usertype=?, token=? where username=?;`, nil, ut, uuid.New().String(), Username)
	return
}

func (db *Sqlite3UserDb) GetUsers() (ret []*User) {
	ret = make([]*User, 0)
	var terr error

	db.mu.Lock()
	defer db.mu.Unlock()
	_ = sqlitex.Exec(
		db.Db, `select * from userdb;`,
		func(stmt *sqlite.Stmt) error {
			var user User
			user.Username = stmt.GetText("username")
			user.Password = stmt.GetText("password")
			user.Token = stmt.GetText("token")
			user.UserType = stmt.ColumnInt(3)
			user.CreatedAt, terr = time.Parse(time.RFC3339, stmt.GetText("createdat"))
			if terr != nil {
				DbL.Println(terr)
				return terr
			}
			ret = append(ret, &user)
			return nil
		})
	return
}

func (db *Sqlite3UserDb) Validate(Username string, Password string) (ut int, ret bool) {
	if !IsValidPasswordLength(Password) {
		return -1, false
	}
	var pw string
	var exists bool
	var serr error

	db.mu.Lock()
	defer db.mu.Unlock()
	serr = sqlitex.Exec(
		db.Db, `select usertype,password from userdb where username=?;`,
		func(stmt *sqlite.Stmt) error {
			exists = true
			ut = stmt.ColumnInt(0)
			pw = stmt.GetText("password")
			return nil
		}, Username)

	if serr != nil {
		return -1, false
	}
	if !exists {
		return -1, false
	}

	serr = bcrypt.CompareHashAndPassword([]byte(pw), []byte(Password))
	return ut, serr == nil
}

func (db *Sqlite3UserDb) ValidateToken(Token string) (user string, ut int, err error) {
	if Token == "" {
		return "", -1, fmt.Errorf("token is empty")
	}
	var exists bool
	db.mu.Lock()
	defer db.mu.Unlock()
	err = sqlitex.Exec(
		db.Db, `select usertype,username from userdb where token=?;`,
		func(stmt *sqlite.Stmt) error {
			exists = true
			ut = stmt.ColumnInt(0)
			user = stmt.GetText("username")
			return nil
		}, Token)

	if err != nil {
		return "", -1, err
	}
	if !exists {
		return "", -1, fmt.Errorf("token doesn't exist")
	}
	if user == "" {
		return "", -1, fmt.Errorf("user doesn't exist")
	}
	return
}

func (db *Sqlite3UserDb) RevokeToken(Token string, NewToken string) (user string, err error) {
	if Token == "" {
		return "", nil
	}
	var exists bool
	db.mu.Lock()
	defer db.mu.Unlock()
	err = sqlitex.Exec(db.Db, `select username from userdb where token=?;`, func(stmt *sqlite.Stmt) error {
		exists = true
		user = stmt.GetText("username")
		return nil
	}, Token)
	if err != nil || !exists {
		return user, err
	}
	err = sqlitex.Exec(db.Db, `update userdb set token=? where token=?;`, nil, NewToken, Token)
	return user, err
}

func (db *Sqlite3UserDb) SetToken(Username string, Token string) (err error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	err = sqlitex.Exec(db.Db, `update userdb set token=? where username=?;`, nil, Token, Username)
	return
}

func (db *Sqlite3UserDb) CheckUserExists(username string) bool {
	var exists bool
	var err = sqlitex.Exec(
		db.Db,
		`select exists(select * from userdb where username = ?);`,
		func(stmt *sqlite.Stmt) error {
			exists = stmt.ColumnInt(0) != 0
			return nil
		}, username)
	if err != nil {
		DbL.Printf("fail to check username exists: %s, err: %v", username, err)
		return false
	}
	return exists
}
