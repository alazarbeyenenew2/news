export function Spinner({ label }: { label?: string }) {
  return (
    <div className="flex flex-col items-center justify-center gap-3 py-10 text-slate-500">
      <div className="h-8 w-8 animate-spin rounded-full border-4 border-brand-light border-t-brand" />
      {label && <p className="text-sm">{label}</p>}
    </div>
  );
}

export function OpenBadge({ isOpen }: { isOpen: boolean }) {
  return (
    <span
      className={`rounded-full px-2 py-0.5 text-xs font-medium ${
        isOpen ? "bg-green-100 text-green-700" : "bg-slate-100 text-slate-500"
      }`}
    >
      {isOpen ? "Open now" : "Closed / unknown"}
    </span>
  );
}

export function Header({ title, back }: { title: string; back?: () => void }) {
  return (
    <header className="sticky top-0 z-10 flex items-center gap-3 border-b border-slate-100 bg-white/90 px-4 py-3 backdrop-blur">
      {back && (
        <button
          onClick={back}
          className="rounded-full p-1 text-slate-500 hover:bg-slate-100"
          aria-label="Back"
        >
          ←
        </button>
      )}
      <h1 className="text-lg font-semibold text-slate-900">{title}</h1>
    </header>
  );
}
