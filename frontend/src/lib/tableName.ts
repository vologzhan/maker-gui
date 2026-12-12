export type TablePair = readonly [string, string]

export function m2mTableName(tables: TablePair): string {
  return tables.filter((table) => table !== '').join('_')
}

export function followTableName(name: string, oldTables: TablePair, newTables: TablePair): string {
  const follows = name.trim() === '' || name === m2mTableName(oldTables)
  return follows ? m2mTableName(newTables) : name
}
