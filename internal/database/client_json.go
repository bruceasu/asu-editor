package database

import (
	"bytes"
	"encoding/json"
	"errors"
)

type documentCell struct {
	key   string
	value json.RawMessage
}

type documentRow []documentCell

func newJSONDecoder(data []byte) *json.Decoder {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	return decoder
}

func (row *documentRow) UnmarshalJSON(data []byte) error {
	decoder := newJSONDecoder(data)
	start, err := decoder.Token()
	if err != nil || start != json.Delim('{') {
		return errors.New("expected an object from the database client")
	}
	*row = nil
	for decoder.More() {
		key, err := decoder.Token()
		if err != nil {
			return err
		}
		var value json.RawMessage
		if err := decoder.Decode(&value); err != nil {
			return err
		}
		*row = append(*row, documentCell{key.(string), value})
	}
	_, err = decoder.Token()
	return err
}

func documentsResult(docs []documentRow, truncated bool) Result {
	var result rowResult
	index := make(map[string]int)
	for _, document := range docs {
		if len(result.Rows) >= maxRows {
			result.Truncated = true
			break
		}
		var added []string
		for _, field := range document {
			if _, ok := index[field.key]; !ok {
				index[field.key] = len(result.Columns) + len(added)
				added = append(added, field.key)
			}
		}
		width := len(result.Columns) + len(added)
		if width > maxColumns || (len(result.Rows)+1)*width > maxCells {
			result.Truncated = true
			break
		}
		row := make([]any, width)
		for _, field := range document {
			token := field.value
			if string(token) == "null" {
				continue
			}
			if token[0] == '"' {
				var value string
				if json.Unmarshal(token, &value) == nil {
					row[index[field.key]] = safeText(value)
					continue
				}
			}
			row[index[field.key]] = string(token)
		}
		if !result.add(row) {
			break
		}
		if len(added) > 0 {
			result.Columns = append(result.Columns, added...)
			for i := 0; i < len(result.Rows)-1; i++ {
				result.Rows[i] = append(result.Rows[i], make([]any, len(added))...)
			}
		}
	}
	result.Truncated = result.Truncated || truncated
	return result.Result
}
