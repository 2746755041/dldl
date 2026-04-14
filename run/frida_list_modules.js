const names = Process.enumerateModules().map(m => m.name).filter(n => /mono|UnityPlayer|dldl|ops/i.test(n));
console.log(JSON.stringify(names, null, 2));
