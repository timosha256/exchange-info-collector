import { ThemeToggle } from "@/components/theme-toggle";

export const Header: React.FC = () => {
    return (
        <header className="w-full px-5 flex justify-between items-center gap-3">
            <ThemeToggle />
        </header>
    )
}