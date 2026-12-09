import { MicroVM } from "@aerol-ai/aerolvm-sdk"

const avm = new MicroVM() // reads SB_API_URL and SB_API_TOKEN
const sb = await avm.create({ image: "ubuntu:22.04", cpu: 1, memoryMB: 1024 })
console.log((await sb.exec("echo hello")).stdout) // hello
await sb.destroy()
