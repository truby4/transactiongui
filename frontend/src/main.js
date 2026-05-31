import "./app.css";
import "./splash.css";
import "./table.css";
import "./toolbar.css";

import {
  RenderApp,
  OpenFile,
  CloseFile,
  ApplyFilter,
} from "../wailsjs/go/main/App";

const app = document.querySelector("#app");

function replaceScreen(html) {
  app.innerHTML = html;
}

RenderApp().then(replaceScreen).catch(console.error);

app.addEventListener("click", async (event) => {
  const button = event.target.closest(
    "button[data-action]",
  );
  if (!button) return;

  if (button.dataset.action === "openfile") {
    replaceScreen(await OpenFile());
  }
  if (button.dataset.action === "closefile") {
    replaceScreen(await CloseFile());
  }
});

app.addEventListener("change", async (event) => {
  if (!event.target.matches("#side-filter, #nozzle-filter"))
    return;

  const side = app.querySelector("#side-filter").value;
  const nozzle = app.querySelector("#nozzle-filter").value;

  replaceScreen(await ApplyFilter(side, nozzle));
});
