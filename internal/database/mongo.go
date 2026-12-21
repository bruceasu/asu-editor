package database

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"strings"
)

//go:embed mongo_syntax.js
var mongoSyntaxScript string

const mongoCommandScript = `
const input = require('fs').readFileSync(0, 'utf8').trim();
const command = EJSON.parse(input.startsWith('{') ? input : mongoCRUD(input), {relaxed: false});
const name = process.env.ASU_MONGO_DATABASE;
const database = new Mongo(process.env.ASU_MONGO_URI).getDB(name);
const reply = database.runCommand(command);
if (!reply.ok || (reply.writeErrors && reply.writeErrors.length) || reply.writeConcernError) {
  throw new Error(EJSON.stringify(reply, {relaxed: false}));
}
const result = {documents: [reply], truncated: false};
if (reply.cursor) {
  let cursor = reply.cursor;
  const collection = cursor.ns.slice(name.length + 1);
  result.documents = cursor.firstBatch.slice(0, 1001);
  while (result.documents.length < 1001 && String(cursor.id) !== '0') {
    cursor = database.runCommand({
      getMore: cursor.id, collection, batchSize: 1001 - result.documents.length
    }).cursor;
    result.documents.push(...cursor.nextBatch);
  }
  result.truncated = result.documents.length > 1000 || String(cursor.id) !== '0';
  result.documents.length = Math.min(result.documents.length, 1000);
  if (String(cursor.id) !== '0') database.runCommand({killCursors: collection, cursors: [cursor.id]});
}
print(EJSON.stringify(result, {relaxed: false}));
`

func (r Runner) runMongo(ctx context.Context, conn Connection, command string) (Result, error) {
	if conn.Database == "" {
		return Result{}, errors.New("enter a MongoDB database name")
	}
	if !strings.HasPrefix(conn.Address, "mongodb://") && !strings.HasPrefix(conn.Address, "mongodb+srv://") {
		return Result{}, errors.New("use a MongoDB connection URL")
	}
	command = strings.TrimSpace(command)
	if strings.HasPrefix(command, "{") {
		var input documentRow
		if err := json.Unmarshal([]byte(command), &input); err != nil || len(input) == 0 {
			return Result{}, errors.New("enter a MongoDB Extended JSON command document")
		}
	} else if !strings.HasPrefix(command, "db.") {
		return Result{}, errors.New("enter a MongoDB command such as db.users.find({})")
	}
	out, err := r.runClient(ctx, "mongo", command, []string{"ASU_MONGO_URI=" + conn.Address, "ASU_MONGO_DATABASE=" + conn.Database},
		[]string{"--nodb", "--norc", "--quiet", "--eval", mongoSyntaxScript + mongoCommandScript})
	if err != nil {
		return Result{}, err
	}
	var reply struct {
		Documents json.RawMessage `json:"documents"`
		Truncated bool            `json:"truncated"`
	}
	if err := json.Unmarshal(out, &reply); err != nil || len(reply.Documents) == 0 {
		return Result{}, errors.New("mongosh returned an invalid command result")
	}
	var docs []documentRow
	if err := json.Unmarshal(reply.Documents, &docs); err != nil {
		return Result{}, err
	}
	result := documentsResult(docs, reply.Truncated)
	if len(result.Rows) == len(docs) {
		if text, err := json.MarshalIndent(reply.Documents, "", "  "); err == nil && len(text) <= maxResultBytes {
			result.Text = string(text)
		}
	}
	return result, nil
}
