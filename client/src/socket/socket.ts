type OutgoingMessage = {
    type: string;
    message: unknown;
};

class Socket {
    public ws: WebSocket;

    constructor() {
        const protocol = window.location.protocol === "https:" ? "wss" : "ws";
        const host = window.location.hostname || "localhost";
        const port = 8080;

        this.ws = new WebSocket(`${protocol}://${host}:${port}/ws`);

        this.ws.onopen = () => {
            console.log("WebSocket connected to backend");
            const message = {
                "hello": "this is a message from client side!",
                code: 1,
            }
            socket.send("Hello", message)
        };

        this.ws.onmessage = (event: MessageEvent) => {
            this.incomingMessage(event);
        };

        this.ws.onerror = (event: Event) => {
            console.error("WebSocket error:", event);
        };

        this.ws.onclose = () => {
            console.log("WebSocket connection closed");
        };
    }

    send(type: string, message: unknown) {
        if (this.ws.readyState !== WebSocket.OPEN) {
            console.warn("WebSocket not open, cannot send message");
            return;
        }

        const payload: OutgoingMessage = { type, message };
        console.log("sending payload: ", payload)
        this.ws.send(JSON.stringify(payload));
    }

    incomingMessage(event: MessageEvent) {
        try {
            const data = JSON.parse(event.data);
            console.log("Received message from server:", data);
            
            // Handle different message types
            if (data.type === "HelloResponse") {
                console.log("Server response:", data.message);
            }
        } catch (error) {
            console.error("Error parsing message from server:", error);
            console.log("Raw message:", event.data);
        }
    }
}

export const socket = new Socket();
