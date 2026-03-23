package web

import "embed"

// Embedded React dashboard built by web-new/ npm build
// New React app serves as index.html
// Legacy D3 files kept for reference during transition
//go:embed index.html assets/* api-bridge.js canvas-engine.js ui-layer.js ui-styles.css
var FS embed.FS
