import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import type { Metadata } from 'next';

export const metadata: Metadata = {
  title: 'Dashboard',
  description: 'Your Ryva workspace overview and activity dashboard',
};

export default function AppPage() {
  return (
    <div className="space-y-6">
      <div className="space-y-2">
        <h1>Dashboard</h1>
        <p className="text-muted-foreground">
          Welcome to Ryva. Your intelligent workspace is ready.
        </p>
      </div>

      <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
        <Card>
          <CardHeader>
            <CardTitle className="text-base">Projects</CardTitle>
          </CardHeader>
          <CardContent>
            <p className="text-2xl font-bold">0</p>
            <p className="text-sm text-muted-foreground">No projects yet</p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="text-base">Tasks</CardTitle>
          </CardHeader>
          <CardContent>
            <p className="text-2xl font-bold">0</p>
            <p className="text-sm text-muted-foreground">No tasks yet</p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="text-base">Focus Time</CardTitle>
          </CardHeader>
          <CardContent>
            <p className="text-2xl font-bold">0h</p>
            <p className="text-sm text-muted-foreground">Start tracking</p>
          </CardContent>
        </Card>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Getting Started</CardTitle>
          <CardDescription>Complete these steps to get the most out of Ryva</CardDescription>
        </CardHeader>
        <CardContent>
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
        </CardContent>
      </Card>
    </div>
  );
}
