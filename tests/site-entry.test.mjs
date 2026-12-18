import test from "node:test";
import assert from "node:assert/strict";
import {readFileSync,existsSync} from "node:fs";
import {resolve} from "node:path";
test("GitHub Pages main root serves interactive entry with local assets",()=>{
 const html=readFileSync("index.html","utf8");
 for(const m of html.matchAll(/(?:src|href)="(web\/[^"]+)"/g)) {
   if(!m[1].includes("vendor/face_mesh/")) assert.ok(existsSync(resolve(m[1].split("?")[0])),m[1]);
 }
 assert.match(html,/id="avatarCanvas"/);
 assert.match(html,/id="chatInput"/);
 assert.match(html,/src="web\/transport.js(?:\?[^"]+)?"/);
 assert.match(html,/src="web\/app.js(?:\?[^"]+)?"/);
 assert.ok(existsSync(".nojekyll"));
 const app=readFileSync("web/app.js","utf8");
 assert.match(app,/document\.currentScript\.src/);
 assert.match(app,/new URL\("characters.json", ASSET_ROOT\)/);
 assert.match(readFileSync("web/index.html","utf8"),/url=\.\.\//);
});

test("Face Mesh eval is isolated from main-page credentials",()=>{
 const html=readFileSync("index.html","utf8");
 assert.doesNotMatch(html,/'unsafe-eval'/);
 assert.match(html,/web\/face-mesh-bridge.js/);
 assert.match(readFileSync("web/face-mesh-bridge.js","utf8"),/setAttribute\("sandbox","allow-scripts"\)/);
 assert.match(readFileSync("web/face-mesh-frame.html","utf8"),/'unsafe-eval'/);
 assert.match(readFileSync("web/app.js","utf8"),/Avatar sẵn sàng/);
});
