package main

import _ "embed"

type staticAsset struct {
	data []byte
	gzip bool
}

//go:embed assets/404.html
var assetBytes0 []byte
//go:embed assets/_next/static/XbDhnH6rqSDF3sucTRyaY/_buildManifest.js.gz
var assetBytes1 []byte
//go:embed assets/_next/static/XbDhnH6rqSDF3sucTRyaY/_ssgManifest.js.gz
var assetBytes2 []byte
//go:embed assets/_next/static/chunks/255-15b9cc804e0d9c7d.js.gz
var assetBytes3 []byte
//go:embed assets/_next/static/chunks/31-ee193eadfdf0b7ec.js.gz
var assetBytes4 []byte
//go:embed assets/_next/static/chunks/4bd1b696-c023c6e3521b1417.js.gz
var assetBytes5 []byte
//go:embed assets/_next/static/chunks/app/_not-found/page-62476c93c2e8214b.js.gz
var assetBytes6 []byte
//go:embed assets/_next/static/chunks/app/layout-d460b27f5ef91de6.js.gz
var assetBytes7 []byte
//go:embed assets/_next/static/chunks/app/page-f86b867616a2ba92.js.gz
var assetBytes8 []byte
//go:embed assets/_next/static/chunks/framework-28b60818f5cffd83.js.gz
var assetBytes9 []byte
//go:embed assets/_next/static/chunks/main-2ee3df819357997f.js.gz
var assetBytes10 []byte
//go:embed assets/_next/static/chunks/main-app-bdc4405c33764f2d.js.gz
var assetBytes11 []byte
//go:embed assets/_next/static/chunks/pages/_app-7d307437aca18ad4.js.gz
var assetBytes12 []byte
//go:embed assets/_next/static/chunks/pages/_error-cb2a52f75f2162e2.js.gz
var assetBytes13 []byte
//go:embed assets/_next/static/chunks/polyfills-42372ed130431b0a.js.gz
var assetBytes14 []byte
//go:embed assets/_next/static/chunks/webpack-4e6bf084ac60582b.js.gz
var assetBytes15 []byte
//go:embed assets/_next/static/css/3b6471e957a86eb8.css.gz
var assetBytes16 []byte
//go:embed assets/index.html
var assetBytes17 []byte
//go:embed assets/index.txt
var assetBytes18 []byte

var staticAssets = map[string]staticAsset{
	"404.html": {data: assetBytes0, gzip: false},
	"_next/static/XbDhnH6rqSDF3sucTRyaY/_buildManifest.js": {data: assetBytes1, gzip: true},
	"_next/static/XbDhnH6rqSDF3sucTRyaY/_ssgManifest.js": {data: assetBytes2, gzip: true},
	"_next/static/chunks/255-15b9cc804e0d9c7d.js": {data: assetBytes3, gzip: true},
	"_next/static/chunks/31-ee193eadfdf0b7ec.js": {data: assetBytes4, gzip: true},
	"_next/static/chunks/4bd1b696-c023c6e3521b1417.js": {data: assetBytes5, gzip: true},
	"_next/static/chunks/app/_not-found/page-62476c93c2e8214b.js": {data: assetBytes6, gzip: true},
	"_next/static/chunks/app/layout-d460b27f5ef91de6.js": {data: assetBytes7, gzip: true},
	"_next/static/chunks/app/page-f86b867616a2ba92.js": {data: assetBytes8, gzip: true},
	"_next/static/chunks/framework-28b60818f5cffd83.js": {data: assetBytes9, gzip: true},
	"_next/static/chunks/main-2ee3df819357997f.js": {data: assetBytes10, gzip: true},
	"_next/static/chunks/main-app-bdc4405c33764f2d.js": {data: assetBytes11, gzip: true},
	"_next/static/chunks/pages/_app-7d307437aca18ad4.js": {data: assetBytes12, gzip: true},
	"_next/static/chunks/pages/_error-cb2a52f75f2162e2.js": {data: assetBytes13, gzip: true},
	"_next/static/chunks/polyfills-42372ed130431b0a.js": {data: assetBytes14, gzip: true},
	"_next/static/chunks/webpack-4e6bf084ac60582b.js": {data: assetBytes15, gzip: true},
	"_next/static/css/3b6471e957a86eb8.css": {data: assetBytes16, gzip: true},
	"index.html": {data: assetBytes17, gzip: false},
	"index.txt": {data: assetBytes18, gzip: false},
}
