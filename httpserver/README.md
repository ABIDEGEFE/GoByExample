## Architecture & Core Components

### HTTP Client
The **HTTP client** initiates data requests to a server. Before sending a request, it performs several key steps:
1. Parses the target URL.
2. Checks the local cache for a resolved IP address.
3. Queries a DNS server if the hostname is not cached.
4. Initiates a **TCP handshake** (or uses an alternative transport protocol such as **UDP** or **QUIC**) to establish a connection with the server.

> 📁 See the simulated client implementation in the [`/httpclient`](../httpclient) folder.

---

### Local Cache
The **local cache** is a fast, in-memory store that saves previously resolved hostnames and their corresponding IP addresses. By checking this cache first, the client (such as a browser) can resolve addresses immediately without making external network requests to a DNS server.

---

### DNS Server
A **DNS (Domain Name System) server** maps human-readable hostnames to their corresponding public IP addresses. When a hostname is not cached locally, the client queries a hierarchical resolution chain—starting from the nearest local resolver and escalating up to the **root DNS servers**—until the target IP address is found.

---

### TCP (Transmission Control Protocol)
**TCP** is a transport protocol that governs reliable, ordered communication between a client and the server. Before exchanging data, both sides establish a connection using a **three-way handshake** (`SYN` → `SYN-ACK` → `ACK`). 

Depending on network requirements, other transport protocols may be used instead—for example, **UDP** or **QUIC** are often preferred over TCP for low-latency, real-time communication.

> 📁 See the simulated TCP handshake implementation in the [`/network`](../network) folder.

---

### HTTP Server
The **HTTP server** listens on a unique public IP address and port to handle incoming client requests. Upon receiving a request, it parses and processes the payload, interacts with a database if needed to fetch, store, or update data, and returns the appropriate HTTP response to the client.
