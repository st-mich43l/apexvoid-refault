// What there is to look at, as a list on the darker side of the panel. A narrow
// window gets the same list as one field.

export type Item = { id: string; title: string; mark?: string; file?: boolean };
export type ItemGroup = { name: string; items: Item[] };

export function SideList({ groups, current, onChoose }: { groups: ItemGroup[]; current: string; onChoose: (id: string) => void }) {
  return (
    <nav className="desk-list" aria-label="What to look at">
      {groups.filter((group) => group.items.length > 0).map((group) => (
        <div key={group.name}>
          <h2>{group.name}</h2>
          <ul>
            {group.items.map(({ id, title, mark, file }) => (
              <li key={id}>
                <button type="button" aria-current={current === id ? "true" : undefined} onClick={() => onChoose(id)} className={file ? "is-file" : undefined}>
                  <span>{title}</span>
                  {mark && <> <small>{mark}</small></>}
                </button>
              </li>
            ))}
          </ul>
        </div>
      ))}
      <label className="desk-pick">
        What to look at
        <select value={current} onChange={(event) => onChoose(event.target.value)}>
          {groups.filter((group) => group.items.length > 0).map((group) => (
            <optgroup key={group.name} label={group.name}>
              {group.items.map(({ id, title, mark }) => <option key={id} value={id}>{title}{mark ? ` (${mark})` : ""}</option>)}
            </optgroup>
          ))}
        </select>
      </label>
    </nav>
  );
}
