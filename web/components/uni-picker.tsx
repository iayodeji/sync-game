"use client";

import type { Uni } from "@/lib/api";

const groups: { kind: Uni["kind"]; label: string }[] = [
  { kind: "federal", label: "Federal" },
  { kind: "state", label: "State" },
  { kind: "private", label: "Private" },
];

export function UniPicker({ unis, value, onChange, id = "uni" }: { unis: Uni[]; value: string; onChange: (id: string) => void; id?: string }) {
  return (
    <label className="field" htmlFor={id}>
      Your university
      <select id={id} value={value} onChange={(e) => onChange(e.target.value)} required>
        <option value="" disabled>
          Pick your school…
        </option>
        {groups.map((g) => (
          <optgroup key={g.kind} label={g.label}>
            {unis
              .filter((u) => u.kind === g.kind)
              .sort((a, b) => a.short.localeCompare(b.short))
              .map((u) => (
                <option key={u.id} value={u.id}>
                  {u.short} · {u.name}
                </option>
              ))}
          </optgroup>
        ))}
      </select>
    </label>
  );
}
