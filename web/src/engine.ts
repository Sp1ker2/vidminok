import { shallowRef } from 'vue'
import file from './engine/engine.wasm.gz?url'
import './engine/wasm_exec.js'

export type Case = 'nominative' | 'genitive' | 'dative' | 'accusative' | 'instrumental' | 'locative' | 'vocative'
export interface Name { family: string; given: string; patronymic: string; gender: 'm' | 'f'; greeting: string; cases: Record<Case, string> }
export type Result<T> = { ok: true; data: T } | { ok: false; code: string; message: string }

/** loading, ready or failed: the page says so, and what is already on it stays. */
export const state = shallowRef<'loading' | 'ready' | 'failed'>('loading')

/** The API itself, compiled to WebAssembly. Names do not leave the browser. */
export async function start() {
  state.value = 'loading'
  try {
    const answer = await fetch(file)
    if (!answer.ok) throw new Error(String(answer.status))
    let bytes = await answer.arrayBuffer()
    // Some servers unpack .gz themselves.
    if (new Uint8Array(bytes)[0] === 0x1f)
      bytes = await new Response(new Blob([bytes]).stream().pipeThrough(new DecompressionStream('gzip'))).arrayBuffer()
    const go = new Go()
    const { instance } = await WebAssembly.instantiate(bytes, go.importObject)
    void go.run(instance)
    state.value = 'ready'
  } catch {
    state.value = 'failed'
  }
}

export function ask<T>(path: string, query: Record<string, string>, body?: unknown): Result<T> | null {
  if (state.value !== 'ready') return null
  const r = vidminok(body ? 'POST' : 'GET', `${path}?${new URLSearchParams(query)}`, body ? JSON.stringify(body) : '')
  const data = JSON.parse(r.body)
  return r.status < 400 ? { ok: true, data } : { ok: false, code: data.error.code, message: data.error.message }
}
