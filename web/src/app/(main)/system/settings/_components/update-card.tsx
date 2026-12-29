"use client";

import * as React from "react";

import { Badge } from "@/components/ui/badge";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { api } from "@/lib/api";

export function UpdateCard() {
  const [current, setCurrent] = React.useState<string>();

  React.useEffect(() => {
    let active = true;
    // The local endpoint returns version metadata without contacting any update provider.
    api.checkUpdate().then((info) => {
      if (active) setCurrent(info.current);
    }).catch(() => {});
    return () => { active = false; };
  }, []);

  return (
    <Card>
      <CardHeader>
        <CardTitle>Version and updates</CardTitle>
        <CardDescription>Automatic updates are disabled in this research archive.</CardDescription>
      </CardHeader>
      <CardContent className="flex flex-wrap items-center gap-2">
        <Badge variant="secondary">Updates disabled</Badge>
        {current && <span className="text-muted-foreground text-sm">Current version: {current}</span>}
      </CardContent>
    </Card>
  );
}
