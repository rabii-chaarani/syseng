// Read metadata from the same transaction as the tasks. Old plan hashes
// are provenance for the original generation, while namespaced amendment
// hashes describe later changes. Preserve their exact text for evidence
// lookup and do not derive an approved revision from the working tree.
package main

import "database/sql"

func metadata(tx *sql.Tx) (map[string]string, error) {
	rows, err := queryRows(tx, func(row scanner) (entry [2]string, err error) {
		err = row.Scan(&entry[0], &entry[1])
		return entry, err
	}, "SELECT name,value FROM metadata ORDER BY name")
	if err != nil {
		return nil, err
	}
	result := make(map[string]string, len(rows))
	for _, entry := range rows {
		result[entry[0]] = entry[1]
	}
	return result, nil
}
