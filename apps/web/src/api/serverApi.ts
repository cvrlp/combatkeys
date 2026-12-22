import { headers } from "next/headers";
import { createApi, type Api } from "./client";

const VISITOR = "x-visitor";

export async function serverApi(): Promise<Api> {
  const visitor = (await headers()).get(VISITOR);
  return createApi(
    process.env.API_URL ?? "http://localhost:8080",
    visitor ? { [VISITOR]: visitor } : {},
  );
}
