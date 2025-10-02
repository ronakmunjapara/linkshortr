package database

import (
	"linkshortr/internal/models"
	"time"
)

func (db *DB) RecordClick(linkID, referrerDomain, deviceType, countryCode string) error {
	query := `INSERT INTO clicks (link_id, clicked_at, referrer_domain, device_type, country_code) 
			  VALUES (?, ?, ?, ?, ?)`
	
	_, err := db.Exec(query, linkID, time.Now().UTC(), referrerDomain, deviceType, countryCode)
	return err
}

func (db *DB) GetClickStats(linkID string) ([]models.Click, error) {
	query := `SELECT id, link_id, clicked_at, referrer_domain, device_type, country_code 
			  FROM clicks WHERE link_id = ? ORDER BY clicked_at DESC`
	
	rows, err := db.Query(query, linkID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var clicks []models.Click
	for rows.Next() {
		var click models.Click
		err := rows.Scan(
			&click.ID, &click.LinkID, &click.ClickedAt,
			&click.ReferrerDomain, &click.DeviceType, &click.CountryCode,
		)
		if err != nil {
			return nil, err
		}
		clicks = append(clicks, click)
	}

	return clicks, nil
}