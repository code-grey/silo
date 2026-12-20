// Crasher: kills itself with a signal after about 40 seconds.
let seconds = 0;
setInterval(() => {
    seconds += 5;
    console.log(`crasher: all fine so far (${seconds}s)`);
    if (seconds >= 40) {
        console.log("crasher: sending myself SIGKILL");
        process.kill(process.pid, "SIGKILL");
    }
}, 5000);
