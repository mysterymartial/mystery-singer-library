# Production Deployment Checklist

Use this checklist before deploying to production.

## ✅ Pre-Deployment Configuration

### Security Settings
- [ ] `API_KEY` is set to a strong, random value (at least 32 characters)
- [ ] `CORS_ORIGIN` is set to your frontend domain (NOT `*`)
- [ ] `KEYSTORE_PASSWORD` is strong and stored securely (never in code)
- [ ] `ENCRYPT_KEYS=true` is set
- [ ] All sensitive environment variables are in secure storage (secrets manager, not .env files)

### Network Configuration
- [ ] `NETWORK` is set correctly (mainnet/testnet)
- [ ] All RPC URLs are correct for your network
- [ ] RPC endpoints are accessible from your deployment environment
- [ ] Test network connectivity to all blockchain RPCs

### Logging & Monitoring
- [ ] `LOG_LEVEL` is set to `info` or `warn` (NOT `debug` in production)
- [ ] `STRUCTURED_LOGGING=true` if using log aggregation
- [ ] Prometheus metrics endpoint is accessible
- [ ] Health check endpoints (`/health` and `/ready`) are configured
- [ ] Alerting is configured (Prometheus + Alertmanager)

### Rate Limiting
- [ ] `RATE_LIMIT_RPS` is set appropriately for your use case
- [ ] `RATE_LIMIT_BURST` is configured
- [ ] Rate limits are tested under load

### Request Limits
- [ ] `MAX_BODY_BYTES` is set appropriately (default 1MB)
- [ ] Request timeouts are configured (default 20s)

## ✅ Infrastructure Setup

### Health Checks
- [ ] Liveness probe configured: `GET /health`
- [ ] Readiness probe configured: `GET /ready`
- [ ] Probe intervals and timeouts are appropriate
- [ ] Failure thresholds are set

### Load Balancer / Reverse Proxy
- [ ] HTTPS/TLS is configured
- [ ] `FORCE_HSTS=true` if behind HTTPS reverse proxy
- [ ] Security headers are verified (use browser dev tools)
- [ ] CORS is working correctly

### Container / Kubernetes
- [ ] Resource limits are set (CPU, memory)
- [ ] Health checks are configured in deployment
- [ ] Secrets are mounted correctly
- [ ] Persistent volumes for keystore are configured
- [ ] Network policies are in place (if using Kubernetes)

### Monitoring
- [ ] Prometheus is scraping metrics
- [ ] Grafana dashboards are configured
- [ ] Alertmanager is configured with email/Slack
- [ ] Alert rules are tested

## ✅ Security Verification

### Headers
- [ ] Security headers are present (check with curl/browser):
  ```bash
  curl -I https://your-domain.com/health
  ```
- [ ] X-Frame-Options: DENY
- [ ] X-Content-Type-Options: nosniff
- [ ] X-XSS-Protection: 1; mode=block
- [ ] Strict-Transport-Security (if HTTPS)
- [ ] Content-Security-Policy

### Authentication
- [ ] API key authentication is working
- [ ] Invalid API keys are rejected
- [ ] Rate limiting is active

### Error Handling
- [ ] Internal errors don't expose stack traces
- [ ] Error responses include request IDs
- [ ] Errors are logged internally

## ✅ Testing

### Functional Tests
- [ ] All API endpoints are tested
- [ ] Health checks return correct status
- [ ] Readiness check returns 200 when ready, 503 when not
- [ ] Metrics endpoint returns data

### Security Tests
- [ ] API key authentication works
- [ ] Invalid requests are rejected
- [ ] Rate limiting works
- [ ] Large requests are rejected (body size limit)
- [ ] Panic recovery works (server doesn't crash)

### Load Tests
- [ ] System handles expected load
- [ ] Rate limiting prevents abuse
- [ ] Memory usage is stable
- [ ] No memory leaks

## ✅ Documentation

- [ ] Environment variables are documented
- [ ] Health check endpoints are documented
- [ ] API documentation is up to date
- [ ] Deployment guide is complete
- [ ] Runbooks are available for common issues

## ✅ Post-Deployment

### Monitoring
- [ ] Check logs for errors
- [ ] Verify metrics are being collected
- [ ] Test alerting (trigger a test alert)
- [ ] Monitor error rates
- [ ] Check response times

### Verification
- [ ] Health checks are passing
- [ ] All plugins are initialized
- [ ] Transactions can be signed
- [ ] RPC connections are working

## 🚨 Emergency Contacts

- [ ] On-call rotation is configured
- [ ] Escalation procedures are documented
- [ ] Rollback procedure is tested

## 📝 Notes

- Keep this checklist updated as you deploy
- Review and update quarterly
- Document any production-specific configurations

