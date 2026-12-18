# Security Policy

## Reporting a Vulnerability

We take security seriously. If you discover a security vulnerability, please report it responsibly.

**Email:** security@relay.dev

Please include:
- Description of the vulnerability
- Steps to reproduce
- Potential impact
- Any suggested fixes

## Security Considerations

### Network Security
- The data protocol (TCP) should only be exposed on trusted networks
- The admin API binds to localhost by default
- Configure a certificate and key to enable TLS on the data listener

### Authentication
- Set `RELAY_PASSWORD` to require a shared password for data connections
- Use TLS when sending credentials over a network

### Persistence Files
- AOF and snapshot files should have restricted permissions
- Never commit real credentials to version control

### Input Validation
- All protocol frames are validated for length and format
- Command arguments are validated for type and arity
- Maximum limits prevent memory exhaustion attacks

## Vulnerability Disclosure Policy

- We aim to respond within 72 hours
- We will provide a fix and release within 30 days
- Credit will be given to reporters (if desired)

## Security Best Practices

When deploying Relay:
1. Run behind a firewall or VPN
2. Use authentication before production deployment
3. Enable TLS for untrusted networks
4. Monitor logs for suspicious activity
5. Keep the software updated
