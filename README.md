# Simplifeed - A Social Media Feed System
A scalable social media application built to explore real-world backend engineering, distributed systems, and real-time communication.

## Backend Features

- Home feed with SQL queries and Redis timelines.
- Celebrity problem handling.
- PostgreSQL-based job queue with retries and dead-letter jobs.
- Multiple background workers.
- Distributed token bucket rate limiter.
- Likes and notifications.
- Real-time updates using Server-Sent Events (SSE).
- Prometheus and Grafana monitoring.
- Docker Compose setup.
- Large-scale load testing with k6.
- Horizontal scaling and PostgreSQL read replicas.

## Frontend Features

Built with React and TypeScript.

- User sign-in.
- Home feed.
- Like posts.
- User profiles.
- Notifications.
- Live updates.
- Nginx for serving the web application.

## Tech Stack

* React
* TypeScript
* PostgreSQL
* Redis
* Node.js
* Prometheus
* Grafana
* Docker Compose
* k6
* Nginx

## Getting Started

Clone the repository:

```bash
  git clone https://github.com/sbthdr/simplifeed.git
  cd simplifeed
```

Start the application:

```bash
  docker compose up --build
```

Stop the application:

```bash
  docker compose down
```

## License

MIT License
