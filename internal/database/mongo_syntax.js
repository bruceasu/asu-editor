// Translate one shell-style operation into a command document without evaluating the input.
function mongoCRUD(source) {
  const token = /\s*(?:("(?:\\.|[^"\\\r\n])*"|'(?:\\.|[^'\\\r\n])*'|[A-Za-z_$][\w$]*|-?(?:0|[1-9]\d*)(?:\.\d+)?(?:[eE][+-]?\d+)?|[()[\]{},.:;])|(\S))/gy;
  let next;
  function advance() {
    const match = token.exec(source);
    if (match?.[2]) invalid();
    next = match?.[1];
  }
  function invalid(message = 'Enter one MongoDB CRUD command with literal arguments') {
    throw new Error(message);
  }
  function consume(wanted) {
    if (next !== wanted) return false;
    advance();
    return true;
  }
  function expect(wanted) {
    if (!consume(wanted)) invalid();
  }
  function name() {
    const value = next;
    if (!value || !/^[A-Za-z_$]/.test(value)) invalid();
    advance();
    return value;
  }
  function quoted() {
    const value = next;
    if (!value || !/^["']/.test(value)) invalid();
    advance();
    if (value[0] === '"') return JSON.stringify(JSON.parse(value));
    const content = value.slice(1, -1).replace(/\\.|"/g, item => {
      if (item === "\\'") return "'";
      return item === '"' ? '\\"' : item;
    });
    return JSON.stringify(JSON.parse('"' + content + '"'));
  }
  function list(end, readItem) {
    const values = [];
    while (!consume(end)) {
      values.push(readItem());
      if (consume(end)) break;
      expect(',');
    }
    return values;
  }
  function literal(depth = 0) {
    if (depth > 100 || !next) invalid();
    if (consume('{')) {
      return '{' + list('}', () => {
        const key = /^["']/.test(next || '') ? quoted() : JSON.stringify(name());
        expect(':');
        return key + ':' + literal(depth + 1);
      }).join(',') + '}';
    }
    if (consume('[')) return '[' + list(']', () => literal(depth + 1)).join(',') + ']';
    if (/^["']/.test(next)) return quoted();
    if (/^(?:-?\d|true$|false$|null$)/.test(next)) {
      const value = next;
      advance();
      return value;
    }
    const constructor = name();
    const type = constructor === 'ObjectId' ? '$oid' : constructor === 'ISODate' ? '$date' : '';
    if (!type) invalid('Use literals, ObjectId("…") or ISODate("…") in MongoDB arguments');
    expect('(');
    const value = quoted();
    expect(')');
    return '{' + JSON.stringify(type) + ':' + value + '}';
  }
  advance();
  expect('db');
  expect('.');
  const receiver = name();
  let collection = JSON.stringify(receiver);
  if (receiver === 'getCollection' && consume('(')) {
    collection = quoted();
    expect(')');
  }
  expect('.');
  const method = name();
  expect('(');
  const args = list(')', () => literal());
  const isObject = value => typeof value === 'string' && value[0] === '{';
  const isArray = value => typeof value === 'string' && value[0] === '[';
  let command;
  switch (method) {
    case 'find':
    case 'findOne': {
      if (args.length > 2 || args.some(arg => !isObject(arg))) invalid();
      const fields = ['"find":' + collection, '"filter":' + (args[0] ?? '{}')];
      if (args[1]) fields.push('"projection":' + args[1]);
      if (method === 'findOne') fields.push('"limit":1');
      const seen = new Set();
      while (method === 'find' && consume('.')) {
        const modifier = name();
        expect('(');
        const arg = literal();
        expect(')');
        const valid = modifier === 'sort' ? isObject(arg) :
          ['limit', 'skip'].includes(modifier) && /^\d+$/.test(arg) && Number(arg) <= 2147483647;
        if (!valid || seen.has(modifier)) invalid('Use sort(), limit() or skip() once each after find()');
        seen.add(modifier);
        fields.push(JSON.stringify(modifier) + ':' + arg);
      }
      command = fields.join(',');
      break;
    }
    case 'insertOne':
    case 'insertMany':
      if (args.length !== 1 || !(method === 'insertOne' ? isObject(args[0]) : isArray(args[0]))) invalid();
      command = '"insert":' + collection + ',"documents":' + (method === 'insertOne' ? '[' + args[0] + ']' : args[0]);
      break;
    case 'updateOne':
    case 'updateMany':
      if (args.length !== 2 || !isObject(args[0]) || !(isObject(args[1]) || isArray(args[1]))) invalid();
      if (isObject(args[1]) && Object.keys(JSON.parse(args[1]))[0]?.[0] !== '$') {
        invalid('Use an update operator such as $set or an update pipeline');
      }
      command = '"update":' + collection + ',"updates":[{"q":' + args[0] + ',"u":' + args[1] + ',"multi":' + (method === 'updateMany') + '}]';
      break;
    case 'deleteOne':
    case 'deleteMany':
      if (args.length !== 1 || !isObject(args[0])) invalid();
      command = '"delete":' + collection + ',"deletes":[{"q":' + args[0] + ',"limit":' + (method === 'deleteOne' ? 1 : 0) + '}]';
      break;
    case 'aggregate':
      if (args.length !== 1 || !isArray(args[0])) invalid();
      command = '"aggregate":' + collection + ',"pipeline":' + args[0] + ',"cursor":{}';
      break;
    default:
      invalid('Use find, findOne, insertOne, insertMany, updateOne, updateMany, deleteOne, deleteMany or aggregate');
  }
  consume(';');
  if (next !== undefined) invalid('Run one MongoDB operation at a time');
  return '{' + command + '}';
}
