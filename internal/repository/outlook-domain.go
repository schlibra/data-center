package repository

import (
	"context"
	"data-center/internal/models"
	"database/sql"
	"time"
)

type OutlookDomain struct {
	Repository
	DB *sql.DB
}

func (od *OutlookDomain) New() error {
	db, err := LoadMySQL()
	od.DB = db
	return err
}
func (od *OutlookDomain) Close() {
	_ = od.DB.Close()
}
func (od *OutlookDomain) Create() (sql.Result, error) {
	return od.DB.Exec("CREATE TABLE IF NOT EXISTS `outlook-domain` (`id` int(11) NOT NULL AUTO_INCREMENT PRIMARY KEY, `name` varchar(255) NOT NULL, `table_id` varchar(255) NOT NULL)")
}
func (od *OutlookDomain) Drop() (sql.Result, error) {
	return od.DB.Exec("DROP TABLE `outlook-domain`")
}
func (od *OutlookDomain) Insert(name string, tableId string) (sql.Result, error) {
	return od.DB.Exec("INSERT INTO `outlook-domain` (`name`, `table_id`) VALUES (?, ?)", name, tableId)
}
func (od *OutlookDomain) SelectById(id int) (row models.OutlookDomainTable, err error) {
	err = od.DB.QueryRow("SELECT * FROM `outlook-domain` WHERE `id` = ?", id).Scan(&row.ID, &row.Name, &row.TableId)
	return row, err
}
func (od *OutlookDomain) SelectAll() (results []models.OutlookDomainTable, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	rows, err := od.DB.QueryContext(ctx, "SELECT * FROM `outlook-domain`")
	if err != nil {
		return nil, err
	}
	defer Close(rows)
	for rows.Next() {
		var result models.OutlookDomainTable
		if err := rows.Scan(&result.ID, &result.Name, &result.TableId); err != nil {
			return nil, err
		}
		results = append(results, result)
	}
	if results == nil {
		results = []models.OutlookDomainTable{}
	}
	return results, nil
}
func (od *OutlookDomain) UpdateById(id int, name string, tableId string) (sql.Result, error) {
	return od.DB.Exec("UPDATE `outlook-domain` SET `name` = ?, `table_id` = ? WHERE `id` = ?", name, tableId, id)
}
func (od *OutlookDomain) DeleteById(id int) (sql.Result, error) {
	return od.DB.Exec("DELETE FROM `outlook-domain` WHERE `id` = ?", id)
}
