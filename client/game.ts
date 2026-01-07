interface Player {
    id: string;
    x: number;
    y: number;
}

interface ServerMessage{
    type:string;
    players: { [id: string]: Player };
}

interface ClientMessage {
    type: string;
    x: number;
    y: number;
}

const canvas = document.getElementById('game') as HTMLCanvasElement;
const ctx = canvas.getContext('2d')!;
let players: { [id: string]: Player } = {};
let myX = 400;
let myY = 300;
let connected = false;


// Connect to server
const ws = new WebSocket('ws://localhost:8080/ws');

ws.onopen = () => {
    console.log('Connected to server');
    connected = true;
};

ws.onmessage = (event) => {
    const msg: ServerMessage = JSON.parse(event.data);
    if (msg.type === 'state') {
        players = msg.players;
    }
};

ws.onclose = () => {
    console.log('Disconnected');
    connected = false;
};

// Track keys
const keys: { [key: string]: boolean } = {};
// keydown for calucaltion the time between them
document.addEventListener('keydown', (e) => {
    keys[e.key] = true;
});

document.addEventListener('keyup', (e) => {
    keys[e.key] = false;
});

// Game loop
const SPEED = 5;

function update() {
    // Move based on keys
    if (keys['ArrowUp'] || keys['w']) myY -= SPEED;
    if (keys['ArrowDown'] || keys['s']) myY += SPEED;
    if (keys['ArrowLeft'] || keys['a']) myX -= SPEED;
    if (keys['ArrowRight'] || keys['d']) myX += SPEED;

    // Keep in bounds
    myX = Math.max(20, Math.min(canvas.width - 20, myX));
    myY = Math.max(20, Math.min(canvas.height - 20, myY));

    // Send position to server
    if (connected) {
        const msg: ClientMessage = { type: 'move', x: myX, y: myY };
        ws.send(JSON.stringify(msg));
    }
}



function render() {
    // Clear
    ctx.fillStyle = '#1a1a2e';
    ctx.fillRect(0, 0, canvas.width, canvas.height);

    // Draw all players
    for (const id in players) {
        const p = players[id];
        
        // Random color based on id
        const hue = hashCode(id) % 360;
        ctx.fillStyle = `hsl(${hue}, 70%, 60%)`;
        
        // Draw circle
        ctx.beginPath();
        ctx.arc(p.x, p.y, 20, 0, Math.PI * 2);
        ctx.fill();
        
        // Draw name
        ctx.fillStyle = 'white';
        ctx.font = '12px Arial';
        ctx.textAlign = 'center';
        ctx.fillText(id, p.x, p.y - 30);
    }
}


function hashCode(str: string): number {
    let hash = 0;
    for (let i = 0; i < str.length; i++) {
        hash = str.charCodeAt(i) + ((hash << 5) - hash);
    }
    return Math.abs(hash);
}

function gameLoop() {
    update();
    render();
    requestAnimationFrame(gameLoop);
}

// Start
gameLoop();
