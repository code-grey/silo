// Shop server: logs orders until you kill it.
const items = ["keyboard", "mouse", "monitor", "webcam", "headset"];
const sessions = [];
let order = 1000;

setInterval(() => {
    order += 1;
    sessions.push(Buffer.alloc(64 * 1024, 1)); // a little memory per order
    if (sessions.length > 160) sessions.shift();
    console.log(`order #${order}: ${items[order % items.length]} - KILL ME from mon or the web page`);
}, 2000);
