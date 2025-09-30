# CLAUDE.md - Development Workflow for CloudShift

## Overview

This document describes the systematic workflow for developing CloudShift, a VCD-compatible API platform. The workflow emphasizes phase-based development, comprehensive testing with VCD CLI, and maintaining complete documentation to enable code regeneration.

## Core Principles

1. **Phase-Based Development**: All features are organized into phases in `cloudshift.md`
2. **VCD CLI Verification**: Every implementation must pass VCD CLI integration tests
3. **Specification-Driven**: `cloudshift.md` contains detailed specifications, API contracts, and requirements for code generation
4. **Continuous Validation**: Lint, test, and verify after every change

## Workflow Steps

### 1. Phase Implementation Process

When instructed to "implement everything until phase X":

1. **Read Complete Documentation**:
   ```bash
   # Read cloudshift.md entirely to understand all phases up to target phase
   cat /home/atraeger/work/cloudshift/cloudshift.md
   ```

2. **Verify Current State**:
   ```bash
   # Check what's already implemented
   make lint
   make test
   make build
   ```

3. **Implement Missing Components**:
   - Follow the exact specifications in `cloudshift.md`
   - Implement phases sequentially (Phase 1, then Phase 2, etc.)
   - Maintain the clean architecture: transport → service → store

4. **Validate Implementation**:
   ```bash
   # Build and test
   make build
   make lint
   make test

   # Start API server for VCD CLI testing
   make run-api

   # Test VCD CLI integration
   vcd login http://localhost:8080 system admin --password changeme
   vcd org list
   vcd org create test-org "Test Organization" --enabled
   vcd org delete test-org
   ```

5. **Update Documentation**:
   - Document any important findings in `cloudshift.md`
   - Update implementation status
   - Add troubleshooting information
   - Record exact VCD CLI commands and expected outputs

### 2. Testing Strategy

#### VCD CLI Integration Tests

**Authentication Testing**:
```bash
# Test complete VCD CLI authentication flow
vcd --debug login http://localhost:8080 system admin --password changeme
# Expected: "admin logged in, org: 'system', vdc: 'None'"

# Verify session persistence
vcd whoami
# Expected: Current user information

# Test logout
vcd logout
# Expected: Session cleanup
```

**Organization CRUD Testing**:
```bash
# Test organization creation
vcd org create test-org "Test Organization" --enabled
# Expected: "Org 'test-org' is successfully created."

# Test organization listing
vcd org list
# Expected: XML list of organizations including test-org

# Test organization deletion
vcd org delete test-org
# Expected: "deleteOrganization: Deleted Organization, status: success"
```

**Error Scenario Testing**:
```bash
# Test invalid operations
vcd org create existing-org "Duplicate Org"
# Expected: Proper error handling

# Test authentication failures
vcd login http://localhost:8080 system invalid-user --password wrong
# Expected: Authentication error
```

#### Automated Testing

**Unit Tests**:
```bash
# Run all unit tests
make test
# Expected: All tests pass with good coverage
```

**Lint Validation**:
```bash
# Check code quality
make lint
# Expected: No linting errors or warnings
```

**Build Verification**:
```bash
# Ensure clean builds
make build
# Expected: Successful binary generation
```

### 3. Documentation Maintenance

#### cloudshift.md Updates

After each phase implementation, update `cloudshift.md` with:

1. **Implementation Status**: Mark phases as ✅ COMPLETED
2. **Code Examples**: Include working code snippets for complex implementations
3. **VCD CLI Commands**: Document exact commands and expected outputs
4. **Troubleshooting**: Record issues encountered and solutions
5. **Architecture Notes**: Document important design decisions

#### Required Specifications for Code Generation

Ensure `cloudshift.md` contains detailed specifications for complete code generation:

**API Specifications**:
- Complete REST endpoint definitions with HTTP methods, paths, and parameters
- VCD-compatible request/response formats and data structures
- Required HTTP headers and status codes
- Authentication and authorization requirements
- Error response specifications

**Database Specifications**:
- Database schema definitions and relationships
- GORM model specifications with field types and constraints
- Migration requirements and procedures
- Connection configuration requirements

**Service Layer Specifications**:
- Business logic requirements and validation rules
- Service interface definitions and method signatures
- Error handling patterns and requirements
- Logging and monitoring specifications

**Infrastructure Specifications**:
- Kubernetes deployment requirements
- Helm chart configuration and dependencies
- Container build requirements and environment variables
- Network policies and service communication patterns

**VCD Compatibility Requirements**:
- Complete VCD API endpoint mappings
- XML namespace and structure requirements
- Authentication flow specifications
- CLI integration requirements and expected behaviors

### 4. Phase Verification Checklist

Before marking a phase complete, verify:

- [ ] All endpoints specified in the phase are implemented
- [ ] VCD CLI commands work as documented
- [ ] Unit tests pass
- [ ] Linting passes
- [ ] Code builds successfully
- [ ] Integration tests pass
- [ ] Documentation is updated with findings
- [ ] Troubleshooting information is recorded

### 5. Development Environment Setup

#### Required Tools
```bash
# Verify all tools are available
make check-tools

# Install development dependencies
make install-tools
```

#### Database Setup
```bash
# Start PostgreSQL (Kind cluster or local)
kubectl port-forward -n cloudshift svc/postgresql 5432:5432 &
```

#### API Server
```bash
# Build and run API server
make build
DB_HOST=localhost DB_PORT=5432 DB_USER=postgres DB_PASSWORD=changeme DB_NAME=cloudshift DB_SSLMODE=disable LOG_LEVEL=debug SERVER_HOST=0.0.0.0 SERVER_PORT=8080 ./bin/cloudshift-api
```

### 6. Debugging Workflow

#### VCD CLI Issues

1. **Enable Debug Logging**:
   ```bash
   vcd --debug [command]
   ```

2. **Check Server Logs**:
   ```bash
   # Monitor API server logs for HTTP requests
   tail -f /var/log/cloudshift-api.log
   ```

3. **Verify Endpoints**:
   ```bash
   # Test endpoints directly
   curl -v http://localhost:8080/api/versions
   curl -v http://localhost:8080/healthz
   ```

#### Common Issues

**XML Parsing Errors**:
- Check VCD XML response format
- Verify Content-Type headers
- Ensure proper XML namespace declarations

**Authentication Failures**:
- Verify session token generation
- Check authentication header format
- Validate VCD CLI capability detection

**Database Connectivity**:
- Test database connection
- Verify migration status
- Check connection string format

### 7. Code Quality Standards

#### Go Code Standards
- Use meaningful variable and function names
- Keep functions small and focused
- Use interfaces for testability
- Follow Go naming conventions
- Add appropriate error handling
- Include proper logging

#### VCD API Compliance
- Follow VMware VCD API specifications
- Maintain proper HTTP status codes
- Use correct Content-Type headers
- Implement proper XML namespace handling
- Support both CloudAPI and Legacy XML APIs

#### Testing Standards
- Unit tests for all service methods
- Integration tests for API endpoints
- VCD CLI compatibility tests
- Error scenario testing
- Performance validation

### 8. Phase Completion Protocol

When a phase is completed:

1. **Final Verification**:
   ```bash
   make clean
   make build
   make test
   make lint
   # All VCD CLI tests pass
   ```

2. **Documentation Update**:
   - Mark phase as ✅ COMPLETED in `cloudshift.md`
   - Add implementation summary
   - Document any design decisions
   - Record troubleshooting information

3. **Commit Changes**:
   ```bash
   git add .
   git commit -m "Complete Phase X: [description]

   ✅ All VCD CLI operations working
   ✅ Tests passing
   ✅ Documentation updated

   🤖 Generated with Claude Code"
   ```

## Future Phase Implementation

When new phases are added to `cloudshift.md`:

1. Read the updated documentation completely
2. Understand the new requirements and dependencies
3. Verify all previous phases still work correctly
4. Implement the new phase following this workflow
5. Update documentation with new findings

## Success Criteria

A phase is considered successfully implemented when:

- All specified VCD CLI commands work correctly
- All unit and integration tests pass
- Code builds without warnings
- Linting passes
- Documentation is comprehensive enough for code regeneration
- Real VCD CLI can perform all operations specified in the phase

This workflow ensures CloudShift maintains VCD compatibility while enabling complete project regeneration from documentation alone.