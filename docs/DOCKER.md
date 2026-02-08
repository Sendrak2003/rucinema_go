# Docker Environment Documentation

This document provides detailed information about the Docker setup for RuCinema microservices.

## Table of Contents

- [Architecture](#architecture)
- [Services](#services)
- [Networks](#networks)
- [Volumes](#volumes)
- [Environment Variables](#environment-variables)
- [Health Checks](#health-checks)
- [Startup Order](#startup-order)
- [Development vs Production](#development-vs-production)
- [Troubleshooting](#troubleshooting)

## Architecture

The RuCinema platform uses a microservices architecture with the following components:

```
┌─────────────────────────────────────────────────────────────────┐
│                         Docker Network                           │
│                      (rucinema-network)                          │
│                                                                   │
│  ┌──────────────┐                                                │
│  │ API Gateway  │ ← HTTP/REST (Port 8080)                       │
│  │   (Gin)      │  