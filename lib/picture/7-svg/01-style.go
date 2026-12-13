// Style is a picture's look on its page, for the skeleton's local mark
// (`general/medium`), in the page's own tokens, so that it turns dark with
// the page. Its classes are the ones SVG writes.
const Style = `
    svg.picture {
      display: block;
      max-width: 100%;
      height: auto;
      margin: 0.25rem 0 0.5rem;
      font: 13px var(--mono);
    }
    .picture .ground {
      fill: var(--bg);
      stroke: var(--line);
    }
    .picture .raised {
      fill: var(--panel);
      stroke: var(--line);
    }
    .picture text {
      fill: var(--fg);
      dominant-baseline: central;
    }
    .picture .lane,
    .picture .label {
      font-weight: 600;
    }
    .picture .note {
      fill: var(--dim);
    }
    .picture .msg {
      fill: none;
      stroke: var(--accent);
      stroke-width: 1.25;
    }
    .picture .head,
    .picture .said {
      fill: var(--accent);
    }
    .picture .said {
      paint-order: stroke;
      stroke: var(--panel);
      stroke-width: 4px;
      stroke-linejoin: round;
    }`
