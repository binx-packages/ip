// Which address Node goes to for a host, by the URL Standard, for
// tests/loosely_test.bx:
//
//     node tools/compare/hosts.mjs 4000 1 > tests/data/hosts.txt
let seed = Number(process.argv[3])
const random = (n) => {
  seed = (seed * 1103515245 + 12345) % 2147483648
  return Math.floor(seed / 65536) % n
}
const one = (list) => list[random(list.length)]

function number(most) {
  const n = random(5) === 0 ? most + random(3) : (random(32768) * 32768 + random(32768)) % (most + 1)
  return one([String(n), String(n), "0" + n.toString(8), "0x" + n.toString(16), "0X" + n.toString(16).toUpperCase(), "00" + n.toString(8)])
}

for (let i = 0; i < Number(process.argv[2]); i++) {
  const parts = []
  const count = 1 + random(5)
  for (let k = 1; k < count; k++) parts.push(number(255))
  parts.push(number(2 ** (8 * Math.max(1, 5 - count)) - 1))
  let text = parts.join(".")
  while (random(4) === 0) {
    const at = random(text.length + 1)
    text = text.slice(0, at) + one([".", "0", "x", "9", "a", "-", "z", ""]) + text.slice(at + random(2))
  }
  if (text === "") continue
  let answer = "-"
  try {
    answer = new URL("http://" + text + "/").hostname
    if (!/^\d+\.\d+\.\d+\.\d+$/.test(answer)) answer = "name"
  } catch {}
  console.log(text + "\t" + answer)
}
