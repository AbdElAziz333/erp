# ERP System (Enterprise Resource Planning)

## Diagrams:

- [Simple System Design](https://lucid.app/lucidchart/8949797b-f1d0-43a1-ae1c-00a45ae65c2e/edit?viewport_loc=-1842%2C416%2C2570%2C1374%2C0_0&invitationId=inv_e4f9ce9c-0885-4889-907a-dd559d005784)

- [ERD Diagram](https://lucid.app/lucidchart/3d4210f6-f973-4acd-a931-ce76381627d2/edit?viewport_loc=-773%2C8%2C2086%2C1116%2C0_0&invitationId=inv_0777507a-386a-40b0-bdfb-a3c4a98e031f)

TODOS:

## All services

- [ ] use Result pattern for the response
- [ ] centralized exception and error handler
- [ ] graceful shutdown
- [ ] load .env and check if running in local or docker or k8s

## api-gateway (8080)

- [ ] Routing traffic
- [ ] Rate Limiting
- [ ] JWT token validation
- [ ] O-Auth2.0 Implementation
- [ ] JWT validation
- [ ] OAuth
- [ ] Rate limiting
- [ ] Service discovery
- [ ] Load balancing

## auth-service (8081)

- [ ] Implement clearing of JWT
- [ ] Extract User credentials from JWT access token
- [ ] Implement Logout Endpoint
- [ ] Implement GetCurrentUser Endpoint

## notification-service (8082)

- [ ] setup configurations for kafka, postgres, redis, etc..
- [ ] setup controllers, services, DTOs, repositories, requests, etc..

## sales-service (8083)

- [ ] setup configurations for kafka, postgres, redis, etc..
- [ ] setup controllers, services, DTOs, repositories, requests, etc..

## finance-service (8084)

- [ ] setup configurations for kafka, postgres, redis, etc..
- [ ] setup controllers, services, DTOs, repositories, requests, etc..

## inventory-service (8085)

- [ ] setup configurations for kafka, postgres, redis, etc..
- [ ] setup controllers, services, DTOs, repositories, requests, etc..

## infra:

- [ ] setup kafka
- [ ] setup prometheus
- [ ] setup grafana

examples for vault:

https://hub.docker.com/r/hashicorp/vault
https://developer.hashicorp.com/vault/docs/configuration
https://pkg.go.dev/github.com/hashicorp/vault/api
https://github.com/hashicorp/vault-examples
https://github.com/hashicorp/vault-examples/blob/main/examples/_quick-start/go/example.go
https://chatgpt.com/c/69933608-cf64-832e-98ae-eeef73c047a1