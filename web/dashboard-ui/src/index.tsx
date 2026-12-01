import { createRoot } from "react-dom/client";
import App from "./App";
import "./index.css";

if (process.env.NODE_ENV !== "development") {
  console.log = () => {};
}

createRoot(document.getElementById("root") as HTMLElement).render(
  // <React.StrictMode>
  <App />
  // </React.StrictMode>
);
