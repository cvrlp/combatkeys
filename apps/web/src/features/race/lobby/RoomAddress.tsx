export function RoomAddress({ code }: { code: string }) {
  return (
    <>
      <span className="text-muted">{window.location.host}/room/</span>
      <span className="text-accent">{code}</span>
    </>
  );
}
