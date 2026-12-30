import type { CSSProperties, JSX } from "react";

type ParticleRaysProps = {
	color?: string;
	particleColor?: string;
	intensity?: number;
	spread?: number;
	particleCount?: number;
	speed?: number;
	rippleStrength?: number;
	lightMode?: boolean;
	className?: string;
	style?: CSSProperties;
};

declare function ParticleRays(props: ParticleRaysProps): JSX.Element;
export default ParticleRays;
