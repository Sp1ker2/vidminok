declare module '*/wasm_exec.js'
declare class Go {
  importObject: WebAssembly.Imports
  run(instance: WebAssembly.Instance): Promise<void>
}
declare function vidminok(method: string, url: string, body: string): { status: number; body: string }
