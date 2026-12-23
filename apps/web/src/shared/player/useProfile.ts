import { useEffect, useState } from "react";
import { api, type Profile } from "@/shared/api/client";

export function useProfile(name: string | undefined) {
  const [profile, setProfile] = useState<Profile | null>(null);
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    if (!name) return;
    let live = true;
    async function load(of: string) {
      try {
        const { data } = await api.GET("/v1/players/{name}", { params: { path: { name: of } } });
        if (!live) return;
        if (!data) throw new Error("GET /v1/players/{name} failed");
        setProfile(data);
      } catch {
        if (live) setFailed(true);
      }
    }
    void load(name);
    return () => {
      live = false;
    };
  }, [name]);

  return { profile, failed };
}
