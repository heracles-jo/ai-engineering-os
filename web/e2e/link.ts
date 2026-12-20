import net from "node:net";

// Link stands between the browser and the Control Plane, so that a test
// can cut the connection and put it back: what a browser on a network
// that drops sees. It also notes how the browser asked for the stream of
// events: with which Last-Event-ID.
export class Link {
  port = 0;
  // One entry for every GET /v1/events that went through: the
  // Last-Event-ID it carried, or "" when it carried none.
  readonly streams: string[] = [];
  private server: net.Server | null = null;
  private sockets = new Set<net.Socket>();

  constructor(private readonly target: number) {}

  // up starts taking connections, on the port it had before if any.
  async up(): Promise<void> {
    const server = net.createServer((client) => {
      const upstream = net.connect({ host: "127.0.0.1", port: this.target });
      this.sockets.add(client);
      this.sockets.add(upstream);
      const end = () => {
        client.destroy();
        upstream.destroy();
        this.sockets.delete(client);
        this.sockets.delete(upstream);
      };
      for (const s of [client, upstream]) {
        s.on("error", end);
        s.on("close", end);
      }
      client.on("data", (chunk: Buffer) => {
        const text = chunk.toString("latin1");
        for (const request of text.matchAll(/GET \/v1\/events HTTP\/1\.1\r\n([\s\S]*?)\r\n\r\n/g)) {
          const id = /(?:^|\r\n)Last-Event-ID: ([^\r\n]*)/i.exec(request[1]);
          this.streams.push(id ? id[1] : "");
        }
      });
      client.pipe(upstream);
      upstream.pipe(client);
    });
    await new Promise<void>((resolve, reject) => {
      server.once("error", reject);
      server.listen(this.port, "127.0.0.1", () => {
        this.port = (server.address() as net.AddressInfo).port;
        resolve();
      });
    });
    this.server = server;
  }

  // down cuts every connection and refuses new ones.
  async down(): Promise<void> {
    const server = this.server;
    if (!server) return;
    this.server = null;
    const closed = new Promise<void>((resolve) => server.close(() => resolve()));
    for (const s of this.sockets) s.destroy();
    this.sockets.clear();
    await closed;
  }
}
