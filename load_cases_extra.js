import $ from "jquery";
function x1() { $("#x1").load("/x1/array", [1, 2]); }
function x2(form) { $("#x2").load("/x2/formdata", new FormData(form)); }
function x3() { $("#x3").load("/x3/null", null); }
function x4() { $("#x4").load("/x4/undefined", undefined); }
function x5(p) { $("#x5").load("/x5/variable-control", p); }
function x6() { $("#x6").load("/x6/emptyarray", []); }
function x7() { $("#x7").load("/x7/newobject", new Object()); }
