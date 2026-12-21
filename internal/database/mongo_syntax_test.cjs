const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const {test} = require('node:test');
const vm = require('node:vm');

const script = fs.readFileSync(path.join(__dirname, 'mongo_syntax.js'), 'utf8');
const mongoCRUD = vm.runInNewContext(script + '\nmongoCRUD');
const command = source => JSON.parse(mongoCRUD(source));

test('translates MongoDB shell CRUD and preserves Extended JSON values', () => {
  assert.deepEqual(command("db.users.find({active: true}).sort({_id: 1}).limit(10);"),
    {find:'users', filter:{active:true}, sort:{_id:1}, limit:10});
  assert.deepEqual(command("db.getCollection('user-list').insertOne({name: 'Ada\\'s account'})"),
    {insert:'user-list', documents:[{name:"Ada's account"}]});
  assert.deepEqual(command('db.users.updateOne({_id: ObjectId("507f1f77bcf86cd799439011")}, {$set: {active: true}})'),
    {update:'users', updates:[{q:{_id:{$oid:'507f1f77bcf86cd799439011'}}, u:{$set:{active:true}}, multi:false}]});
  assert.deepEqual(command('db.users.deleteOne({name: "Ada"})'),
    {delete:'users', deletes:[{q:{name:'Ada'}, limit:1}]});
});

test('rejects executable expressions, multiple statements and accidental replacement updates', () => {
  for (const source of [
    'db.users.find({name: process.env.NAME})',
    'db.users.find({}); db.users.deleteMany({})',
    'db.users.deleteOne()',
    'db.users.updateOne({}, {name: "Ada"})',
    'db.users.find({}).limit(1).limit(2)',
  ]) assert.throws(() => command(source), undefined, source);
});
