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
      // What the browser has sent and this has not yet looked at whole: a
      // request's header may come in more than one piece.
      let unread = "";
      client.on("data", (chunk: Buffer) => {
        unread += chunk.toString("latin1");
        for (;;) {
          const end = unread.indexOf("\r\n\r\n");
          if (end < 0) break;
          const head = unread.slice(0, end);
          unread = unread.slice(end + 4);
          // A body of the request before it may stand in front.
          const at = head.lastIndexOf("GET /v1/events HTTP/1.1\r\n");
          if (at < 0) continue;
          const id = /\r\nLast-Event-ID: ([^\r\n]*)/i.exec(head.slice(at));
          this.streams.push(id ? id[1] : "");
        }
        // The console sends no long bodies: what is left is the start of
        // a header, or a small body that the next header follows.
        if (unread.length > 65536) unread = unread.slice(-4096);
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
