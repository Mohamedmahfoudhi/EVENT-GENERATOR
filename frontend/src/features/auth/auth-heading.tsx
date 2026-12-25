export function AuthHeading({ title, body }: { title: string; body?: string }) {
  return (
    <div className="mb-8">
      <h1 className="text-3xl">{title}</h1>
      {body && <p className="mt-3 text-muted">{body}</p>}
    </div>
  );
}
