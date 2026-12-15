// Runs its arguments as one command with no window, waits, and exits with its code.
var a = WScript.Arguments, parts = [];
for (var i = 0; i < a.length; i++) {
  var s = a(i);
  parts.push(/[\s"]/.test(s) || s === "" ? '"' + s.replace(/"/g, '\\"') + '"' : s);
}
WScript.Quit(new ActiveXObject("WScript.Shell").Run(parts.join(" "), 0, true));
