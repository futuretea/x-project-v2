import type { ReactNode } from "react";
import { SWRConfig } from "swr";

interface SwrTestProviderProps {
	children: ReactNode;
}

export function SwrTestProvider({ children }: SwrTestProviderProps) {
	return (
		<SWRConfig
			value={{
				dedupingInterval: 0,
				provider: () => new Map(),
			}}
		>
			{children}
		</SWRConfig>
	);
}
