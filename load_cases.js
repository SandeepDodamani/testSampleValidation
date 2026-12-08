import $ from "jquery";
// QA BREEZEAI-1559 test cases for jQuery .load()
function ac1a() { $("#ac1a").load("/ac1a/plain"); }
function ac1b() { $("#ac1b").load("/ac1b/callback", function () { console.log("done"); }); }
function ac1c() { $("#ac1c").load("/ac1c/arrow", () => {}); }
function ac2()  { $("#ac2").load("/ac2/object", { id: 1 }); }
function ac2b() { $("#ac2b").load("/ac2b/emptyobj", {}); }
function ac2c() { $("#ac2c").load("/ac2c/objcb", { status: "open" }, function () {}); }
function ac2d() { $("#ac2d").load("/ac2d/comment", /* c */ { id: 1 }); }
function ac3()  { $("#ac3").load("/ac3/string", "id=1"); }
function ac3b() { $("#ac3b").load("/ac3b/tpl", `id=${1}`); }
function ac4(params) { $("#ac4").load("/ac4/variable", params); }
function ac4b() { $("#ac4b").load("/ac4b/call", buildParams()); }
function ac5a() { $.get("/ac5/get", { a: 1 }); }
function ac5b() { $.post("/ac5/post", { a: 1 }); }
function ac5c() { $.ajax({ url: "/ac5/ajax", type: "PUT" }); }
function edge1() { $("#e1").load("/edge/urlsel #part", { q: 1 }); }
function edge2() { $("#e2").load("/edge/ternary", cond ? { a: 1 } : "a=1"); }
