"use client";
import dynamic from "next/dynamic";

const HubApp = dynamic(() => import("./HubApp"), { ssr: false });

export default function Home() {
  return <HubApp />;
}
