import { createServer as createWebServer } from "node:http";
import { createServer as createMailServer } from "node:net";

const SMTP_PORT = Number(process.env.MAILBOX_SMTP_PORT ?? 1025);
const WEB_PORT = Number(process.env.MAILBOX_WEB_PORT ?? 8025);
const KEPT = 500;

interface Email {
  to: string;
  subject: string;
  text: string;
  html: string;
}

const emails: Email[] = [];

function partOf(raw: string, kind: string) {
  const headers = raw.indexOf(`Content-Type: ${kind}`);
  if (headers < 0) return "";
  const start = raw.indexOf("\r\n\r\n", headers) + 4;
  const encoded = raw.slice(start, raw.indexOf("\r\n--", start));
  const bytes = encoded
    .replace(/=\r\n/g, "")
    .replace(/=([0-9A-F]{2})/g, (_, code: string) => String.fromCharCode(parseInt(code, 16)));
  return Buffer.from(bytes, "latin1").toString("utf8");
}

function receive(to: string, raw: string) {
  const email = {
    to,
    subject: /^Subject: (.*)$/m.exec(raw)?.[1].trim() ?? "",
    text: partOf(raw, "text/plain"),
    html: partOf(raw, "text/html"),
  };
  emails.push(email);
  if (emails.length > KEPT) emails.shift();
  console.log(`\n${email.subject}, for ${email.to}\n\n${email.text}`);
}

createMailServer((socket) => {
  let waiting = "";
  let to = "";
  let writing = false;
  const say = (answer: string) => socket.write(`${answer}\r\n`);

  function answer(line: string) {
    const command = line.toUpperCase();
    if (command.startsWith("EHLO")) say("250-mailbox\r\n250 AUTH PLAIN");
    else if (command.startsWith("AUTH")) say("235 welcome");
    else if (command.startsWith("MAIL FROM")) say("250 ok");
    else if (command.startsWith("RCPT TO")) {
      to = /<(.*?)>/.exec(line)?.[1] ?? "";
      say("250 ok");
    } else if (command === "DATA") {
      writing = true;
      say("354 go ahead");
    } else if (command === "QUIT") {
      say("221 bye");
      socket.end();
    } else say("500 unknown command");
  }

  say("220 mailbox");
  socket.on("error", () => {});
  socket.on("data", (chunk) => {
    waiting += chunk.toString("latin1");
    for (;;) {
      const mark = writing ? "\r\n.\r\n" : "\r\n";
      const end = waiting.indexOf(mark);
      if (end < 0) return;
      const said = waiting.slice(0, end);
      waiting = waiting.slice(end + mark.length);
      if (writing) {
        writing = false;
        receive(to, said.replace(/^\.\./gm, "."));
        say("250 saved");
      } else {
        answer(said);
      }
    }
  });
}).listen(SMTP_PORT, "127.0.0.1");

createWebServer((request, response) => {
  if (request.url === "/messages") {
    response.setHeader("Content-Type", "application/json");
    response.end(JSON.stringify(emails));
    return;
  }
  response.setHeader("Content-Type", "text/html; charset=utf-8");
  response.end(emails.at(-1)?.html ?? "No emails yet.");
}).listen(WEB_PORT, "127.0.0.1", () => {
  console.log(`The newest email: http://127.0.0.1:${WEB_PORT}`);
});
