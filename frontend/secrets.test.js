import test from "node:test";
import assert from "node:assert/strict";
import "../web/secrets.js";

const secretWarning = (text) =>
  warningParts(text)
    .map((part) => part.text)
    .join("")
    .trimEnd();

test("each warning points to the original line, including mixed endings", () => {
  const text = "a\r\npassword=demo\r\ntoken=fake\n\rpassword=another";
  const links = warningParts(text).filter((part) => part.line);
  assert.deepEqual(
    links.map((part) => part.line),
    [2, 5, 3],
  );
  assert.deepEqual(
    links.map((part) => text.slice(...lineOffsets(text, part.line))),
    ["password=demo", "password=another", "token=fake"],
  );
});

test("warnings contain only categories and one-based line numbers", () => {
  const text =
    '\uFEFF[Unit]\r\n\r\nEnvironment=API_TOKEN=EXAMPLE_ONLY\r\npassword: "synthetic"\r-----BEGIN OPENSSH PRIVATE KEY-----';
  assert.equal(
    secretWarning(text),
    "Possible token on line 3. Possible password on line 4. Possible private key on line 5.",
  );
});

test("recognize common shell, JSON, URL and authorization forms", () => {
  for (const line of [
    'DB_PASSWORD="fictional"',
    "tool --password fictional",
    '$Password = "fictional"',
    '{"pwd":"fictional"}',
    "postgres://user:fictional@localhost",
  ])
    assert.equal(secretWarning(line), "Possible password on line 1.");
  for (const line of [
    "Authorization: Bearer fictional",
    "Authorization: Basic fictional",
    "tool --api-key fictional",
    "clientSecret=fictional",
    "export AWS_SECRET_ACCESS_KEY=fictional",
    "apiKey: fictional",
    "ghp_" + "x".repeat(25),
    "token=$TOKEN token=fictional",
  ])
    assert.equal(secretWarning(line), "Possible token on line 1.");
});

test("ignore references, empty values, public keys and ordinary instructions", () => {
  for (const line of [
    "password=",
    'password=""',
    "token: ${TOKEN}",
    '--password "$PASSWORD"',
    "KEY=value",
    "Password reset steps",
    "pwd",
    "token=%TOKEN%",
    "-----BEGIN PUBLIC KEY-----",
    "password=*****",
    "Bearer <token>",
    "password: null",
  ]) {
    assert.equal(secretWarning(line), "", line);
  }
});

test("bound repetitive warnings and deduplicate each line", () => {
  assert.equal(
    secretWarning("token=demo token=demo\n".repeat(1000)),
    "Possible token on lines 1, 2, 3, 4, 5 and more.",
  );
});
