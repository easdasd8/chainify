# Security Policy

## Supported Versions

| Version | Supported          |
| ------- | ------------------ |
| 1.0.x   | :white_check_mark: |
| < 1.0   | :x:                |

## Reporting a Vulnerability

We take the security of Chainify seriously. If you believe you have found a security vulnerability, please report it to us as described below.

### How to Report

**Please do NOT report security vulnerabilities through public GitHub issues.**

Instead, please report them via email at: **security@chainify.dev** (or use GitHub's private vulnerability reporting feature if enabled).

### What to Include

Please include the following information in your report:

- A description of the vulnerability
- Steps to reproduce the issue
- Affected version(s)
- Impact assessment (what could an attacker achieve?)
- Any potential mitigations or fixes you've identified

### Response Timeline

- **Acknowledgment**: Within 48 hours
- **Initial Assessment**: Within 5 business days
- **Fix Development**: Varies based on severity and complexity
- **Public Disclosure**: Coordinated disclosure after fix is available

### Security Best Practices for Users

When using Chainify, follow these security recommendations:

1. **Configuration Files**: 
   - Store `config.json` in a secure location
   - Do not commit configuration files with credentials to version control
   - Consider encrypting sensitive configurations

2. **Proxy Credentials**:
   - Use strong, unique passwords for proxy authentication
   - Rotate credentials regularly
   - Never share credentials in plain text

3. **Tor Usage**:
   - Keep Tor daemon updated to the latest version
   - Be aware that exit nodes can see unencrypted traffic
   - Use HTTPS whenever possible

4. **System Proxy Mode**:
   - Only enable system proxy when actively using Chainify
   - Disable when not in use to prevent accidental routing
   - Review bypass list to ensure local services are excluded

5. **VPN Mode** (when fully implemented):
   - Requires administrator/root privileges - understand the risks
   - Review routing rules before enabling
   - Monitor for DNS leaks

### Known Limitations

#### Current Version (1.0.0)

The following are known limitations being addressed in future releases:

1. **VLESS/VMess/Reality/Trojan Protocols**: 
   - Status: Partial implementation
   - Risk: May not provide full protocol security guarantees
   - Mitigation: Use only with trusted servers until fully implemented

2. **VPN Mode Packet Routing**:
   - Status: In development
   - Risk: Incomplete packet forwarding may cause unexpected behavior
   - Mitigation: Use System Proxy mode instead for production use

3. **Logging**:
   - Status: Basic implementation
   - Risk: Sensitive data might appear in logs
   - Mitigation: Review logs before sharing; avoid debug mode in production

4. **Configuration Storage**:
   - Status: Plain text JSON
   - Risk: Credentials stored unencrypted
   - Mitigation: Use file system encryption; restrict file permissions

### Security Audit

Chainify has not undergone a formal third-party security audit as of version 1.0.0. We welcome security researchers to review the codebase and report findings responsibly.

### Code Security Measures

The Chainify team implements the following security measures in development:

- **No Hardcoded Secrets**: All credentials must be provided via configuration
- **Context Propagation**: Network operations support cancellation
- **Input Validation**: Configuration is validated before use
- **Dependency Monitoring**: Regular updates of Go modules
- **Minimal Privileges**: Application requests only necessary permissions

### Responsible Disclosure

We practice responsible disclosure:

1. We will acknowledge your report upon receipt
2. We will work with you to understand and validate the issue
3. We will develop and test a fix
4. We will coordinate a release timeline with you
5. We will publicly acknowledge your contribution (unless you prefer to remain anonymous)

### Security Updates

Security updates will be announced via:
- GitHub Releases
- GitHub Security Advisories
- Project mailing list (if subscribed)

To stay informed about security updates:
1. Watch the repository on GitHub
2. Subscribe to security advisories
3. Regularly check for updates

---

**Last Updated**: 2024

**Contact**: security@chainify.dev
