export default function AppPage() {
  return (
    <div className="space-y-6">
      <div className="space-y-2">
        <h1 className="text-3xl font-bold">App</h1>
        <p className="text-muted-foreground">
          Welcome to Ryva. Your intelligent workspace is ready.
        </p>
      </div>

      <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
        <div className="rounded-lg border bg-card p-6">
          <h3 className="font-semibold">Projects</h3>
          <p className="mt-2 text-2xl font-bold">0</p>
          <p className="text-sm text-muted-foreground">No projects yet</p>
        </div>

        <div className="rounded-lg border bg-card p-6">
          <h3 className="font-semibold">Tasks</h3>
          <p className="mt-2 text-2xl font-bold">0</p>
          <p className="text-sm text-muted-foreground">No tasks yet</p>
        </div>

        <div className="rounded-lg border bg-card p-6">
          <h3 className="font-semibold">Focus Time</h3>
          <p className="mt-2 text-2xl font-bold">0h</p>
          <p className="text-sm text-muted-foreground">Start tracking</p>
        </div>
      </div>

      <div className="rounded-lg border bg-card p-6">
        <h3 className="mb-4 font-semibold">Getting Started</h3>
        <div className="space-y-3">
          <div className="flex items-center gap-3 text-sm">
            <div className="flex h-6 w-6 shrink-0 items-center justify-center rounded-full bg-primary/10 text-primary">
              ✓
            </div>
            <span>Account created</span>
          </div>
          <div className="flex items-center gap-3 text-sm">
            <div className="flex h-6 w-6 shrink-0 items-center justify-center rounded-full bg-primary/10 text-primary">
              ✓
            </div>
            <span>Onboarding completed</span>
          </div>
          <div className="flex items-center gap-3 text-sm text-muted-foreground">
            <div className="flex h-6 w-6 shrink-0 items-center justify-center rounded-full border"></div>
            <span>Create your first project</span>
          </div>
        </div>
      </div>
    </div>
  );
}
