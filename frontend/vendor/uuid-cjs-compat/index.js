'use strict';

const { randomUUID } = require('node:crypto');
const { Buffer } = require('node:buffer');

function writeUuidToBuffer(uuid, buffer, offset) {
  const start = offset ?? 0;

  if (!Number.isInteger(start) || start < 0 || start + 16 > buffer.length) {
    throw new RangeError('UUID buffer range is out of bounds');
  }

  const bytes = Buffer.from(uuid.replace(/-/g, ''), 'hex');
  for (let index = 0; index < bytes.length; index += 1) {
    buffer[start + index] = bytes[index];
  }

  return buffer;
}

function v4(_options, buffer, offset) {
  const uuid = randomUUID();

  if (buffer != null) {
    if (typeof buffer.length !== 'number') {
      throw new TypeError('UUID buffer must be array-like');
    }

    return writeUuidToBuffer(uuid, buffer, offset);
  }

  return uuid;
}

module.exports = {
  v4,
};
