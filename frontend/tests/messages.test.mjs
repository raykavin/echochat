import { test } from 'node:test'
import assert from 'node:assert/strict'
import { merge, draftFor } from '../src/messages.ts'

test('history and reconnects stay ordered without duplicates', () => {
  const page = (seq) => seq.map((sequence) => ({ sequence }))
  const history = page([2, 3])
  const back = merge(history, page([2, 1]))
  assert.deepEqual(merge(back, page([4, 3])), page([1, 2, 3, 4]))
  assert.deepEqual(history, page([2, 3]))
  assert.equal(merge(history, []), history)
})

test('only a retry with the same text reuses the id', () => {
  const original = draftFor('  Olá ')
  assert.equal(draftFor('Olá', original), original)
  assert.notEqual(draftFor('Outra', original).client_id, original.client_id)
  assert.notEqual(draftFor('Olá').client_id, original.client_id)
})
