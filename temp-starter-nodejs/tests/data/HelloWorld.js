function helloWorld() {
    console.log("Hello, World!");
    return "Hello from Node.js!";
}

module.exports = { helloWorld };

if (require.main === module) {
    helloWorld();
}
