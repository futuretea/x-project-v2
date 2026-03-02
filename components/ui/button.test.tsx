import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { Button } from "./button";

describe("Button", () => {
	it("renders with default props", () => {
		render(<Button>Click me</Button>);
		const button = screen.getByRole("button", { name: "Click me" });
		expect(button).toBeDefined();
		expect(button.textContent).toBe("Click me");
	});

	it("applies variant classes correctly", () => {
		render(<Button variant="destructive">Delete</Button>);
		const button = screen.getByRole("button", { name: "Delete" });
		expect(button.className).toContain("bg-destructive");
	});

	it("applies size classes correctly", () => {
		render(<Button size="lg">Large</Button>);
		const button = screen.getByRole("button", { name: "Large" });
		expect(button.className).toContain("h-10");
	});

	it("handles click events", async () => {
		const handleClick = vi.fn();
		render(<Button onClick={handleClick}>Click</Button>);

		await userEvent.click(screen.getByRole("button", { name: "Click" }));

		expect(handleClick).toHaveBeenCalledTimes(1);
	});

	it("can be disabled", () => {
		render(<Button disabled>Disabled</Button>);
		const button = screen.getByRole("button", { name: "Disabled" });
		expect(button.hasAttribute("disabled")).toBe(true);
	});

	it("renders as child when asChild is true", () => {
		render(
			<Button asChild>
				<a href="/">Link Button</a>
			</Button>,
		);
		const link = screen.getByRole("link", { name: "Link Button" });
		expect(link).toBeDefined();
		expect(link.tagName).toBe("A");
	});
});
