
export async function toast({ text }) {
  host.ui.toast(text);
  return "ok";
}
export async function manyToasts() {
  for (let i = 0; i < 20; i++) host.ui.toast("toast " + i);
  return "ok";
}
export async function toastBad({ kind }) {
  let value;
  if (kind === "toJSONObject") value = { toJSON: () => "encoded" };
  if (kind === "boxedString") value = new String("boxed");
  if (kind === "object") value = { text: "object" };
  if (kind === "array") value = ["array"];
  if (kind === "number") value = 42;
  if (kind === "boolean") value = true;
  if (kind === "null") value = null;
  if (kind === "undefined") value = undefined;
  if (kind === "function") value = () => "function";
  if (kind === "symbol") value = Symbol("symbol");
  host.ui.toast(value);
  return "ok";
}
export async function dialog({ options }) {
  return await host.ui.dialog(options);
}
export async function dialogWithBadOptional({ kind }) {
  const options = { title: "T" };
  if (kind === "messageFunction") options.message = () => {};
  if (kind === "confirmSymbol") options.confirmText = Symbol("confirm");
  if (kind === "cancelObject") options.cancelText = { toJSON: () => "cancel" };
  if (kind === "dangerFunction") options.danger = () => true;
  return await host.ui.dialog(options);
}
