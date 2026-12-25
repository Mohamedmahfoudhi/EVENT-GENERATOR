import { Door } from "@/components/brand/door";
import { Logo } from "@/components/brand/logo";
import { LanguageSelect } from "@/components/layout/language-select";

export default function AuthLayout({ children }: LayoutProps<"/">) {
  return (
    <div className="grid min-h-dvh lg:grid-cols-[1fr_minmax(24rem,42%)]">
      <div className="flex flex-col px-4 py-5 sm:px-8">
        <header className="flex items-center justify-between">
          <Logo />
          <LanguageSelect />
        </header>
        <main className="mx-auto w-full max-w-sm flex-1 py-12 lg:content-center">{children}</main>
      </div>
      <div className="hidden overflow-hidden bg-wall lg:sticky lg:top-0 lg:flex lg:h-dvh lg:items-end lg:justify-center lg:px-10 lg:pt-10">
        <Door className="max-h-full w-full max-w-md" />
      </div>
    </div>
  );
}
