import Link from "next/link";

export default function RoomNotFound() {
  return (
    <main className="mx-auto flex w-full max-w-page flex-1 flex-col items-center justify-center gap-4 px-6">
      <h1 className="text-lg">This race room doesn&apos;t exist or has closed.</h1>
      <Link href="/" className="text-sm text-accent hover:underline">
        Back to the typing test
      </Link>
    </main>
  );
}
