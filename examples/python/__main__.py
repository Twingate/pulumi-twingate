import pulumi
import pulumi_tls as tls
import pulumi_twingate as tg

# Create a Twingate remote network
remote_network = tg.TwingateRemoteNetwork("test_network_py", name="Office PY")

# Create a Twingate service account
service_account = tg.TwingateServiceAccount("ci_cd_account_py", name="CI CD Service PY")
service_account2 = tg.TwingateServiceAccount("ci_cd_account_py_2", name="CI CD Service PY 2")

# Create a Twingate service key
service_account_key = tg.TwingateServiceAccountKey("ci_cd_key_py", name="CI CD Key PY", service_account_id=service_account.id)

# Create a Twingate connector
tggcp_connector = tg.TwingateConnector("twingateConnectorPY", remote_network_id=remote_network.id)

# Create Twingate groups
tg_group = tg.TwingateGroup("twingateGroup", name="demo group PY")
tg_group2 = tg.TwingateGroup("twingateGroup2", name="demo group PY 2")


# To see service_account_key, execute command `pulumi stack output --show-secrets`
pulumi.export("service_account_key", service_account_key.token)


# Get group id by name
def get_group_id(group_name):
    group = tg.get_twingate_groups_output(name=group_name).groups[0]
    return group.id


# Create a Twingate Resource and configure resource permission
twingate_resource = tg.TwingateResource(
    "twingate_home_page_py",
    name="Twingate Home Page PY test updated",
    address="www.twingate.com",
    remote_network_id=remote_network.id,
    access_groups=[
        {
            "groupId": tg_group.id,
        },
        {
            "groupId": tg_group2.id,
        }
    ],
    access_services=[
        {
            "serviceAccountId": service_account.id,
        },
        {
            "serviceAccountId": service_account2.id,
        }
    ],
    protocols={
        "allowIcmp": True,
        "tcp": {
            "policy": "RESTRICTED",
            "ports": ["80"],
        },
        "udp": {
            "policy": "ALLOW_ALL",
        },
    }
)

# Example: Create a Resource with JIT (Just-In-Time) Access Policies
# Demonstrates group-specific access policies with different configurations:
# - Group 1: AUTO_LOCK with automatic approval (7 day duration)
# - Group 2: ACCESS_REQUEST with manual approval (2 hour duration)
jit_resource = tg.TwingateResource(
    "jit_resource_py",
    name="JIT Access Resource PY",
    address="internal-app.example.com",
    remote_network_id=remote_network.id,
    access_policies=[
        tg.TwingateResourceAccessPolicyArgs(
            mode="AUTO_LOCK",
            duration="7d",
            approval_mode="MANUAL",
        )
    ],
    access_groups=[
        tg.TwingateResourceAccessGroupArgs(
            group_id=tg_group.id,
            # Auto-lock: Access automatically expires after duration
            access_policies=[
                tg.TwingateResourceAccessGroupAccessPolicyArgs(
                    mode="AUTO_LOCK",
                    approval_mode="AUTOMATIC",
                    duration="7d",
                )
            ],
        ),
        tg.TwingateResourceAccessGroupArgs(
            group_id=tg_group2.id,
            # Access request: Requires manual approval before granting access
            access_policies=[
                tg.TwingateResourceAccessGroupAccessPolicyArgs(
                    mode="ACCESS_REQUEST",
                    approval_mode="MANUAL",
                    duration="2h",
                )
            ],
        )
    ],
    protocols={
        "tcp": {
            "policy": "RESTRICTED",
            "ports": ["443", "8080"],
        },
    }
)

# Get Twingate connector and filter results
result = tg.get_twingate_connectors(name_contains="t")

# Access the connectors property of the returned result
connectors = result.connectors

# Print the list of connectors
for connector in connectors:
    print(f"Connector ID: {connector.remote_network_id}, Name: {connector.name}")

# Create a Twingate DNS Filtering Profile
example_profile = tg.TwingateDNSFilteringProfile("exampleProfilePY",
    name="PY Pulumi DNS Filtering Profile",
    priority=2,
    fallback_method="AUTO",
    groups=[
        tg_group.id
    ],
    allowed_domains=tg.TwingateDNSFilteringProfileAllowedDomainsArgs(
        is_authoritative=False,
        domains=[
            "twingate.com",
            "zoom.us"
        ]
    ),
    denied_domains=tg.TwingateDNSFilteringProfileDeniedDomainsArgs(
        is_authoritative=True,
        domains=[
            "evil.example"
        ]
    ),
    content_categories=tg.TwingateDNSFilteringProfileContentCategoriesArgs(
        block_adult_content=True
    ),
    security_categories=tg.TwingateDNSFilteringProfileSecurityCategoriesArgs(
        block_dns_rebinding=False,
        block_newly_registered_domains=False
    ),
    privacy_categories=tg.TwingateDNSFilteringProfilePrivacyCategoriesArgs(
        block_disguised_trackers=True
    )
)

# ---------------------------------------------------------------------------
# Twingate Gateway, CAs, and SSH Resource
# ---------------------------------------------------------------------------
# Generate an RSA CA key + self-signed X.509 certificate at deploy time using
# the Pulumi tls provider. For prod, replace with your own PKI material.
x509_key = tls.PrivateKey("x509_key_py", algorithm="RSA", rsa_bits=4096)
x509_cert = tls.SelfSignedCert(
    "x509_cert_py",
    private_key_pem=x509_key.private_key_pem,
    is_ca_certificate=True,
    validity_period_hours=8760,  # 1 year
    allowed_uses=[
        "key_encipherment",
        "digital_signature",
        "cert_signing",
        "crl_signing",
    ],
    subject={
        "common_name": "pulumi-twingate-tls-ca-py",
        "organization": "Twingate Example",
    },
)

tls_ca = tg.TwingateX509CertificateAuthority(
    "tls_ca_py",
    name="Pulumi TLS CA PY",
    certificate=x509_cert.cert_pem,
)

# Generate an ed25519 SSH CA key — its public_key_openssh is the OpenSSH-format key.
ssh_key = tls.PrivateKey("ssh_key_py", algorithm="ED25519")
ssh_ca = tg.TwingateSSHCertificateAuthority(
    "ssh_ca_py",
    name="Pulumi SSH CA PY",
    public_key=ssh_key.public_key_openssh,
)

# Gateway sits in the remote network and brokers traffic for downstream resources.
gateway = tg.TwingateGateway(
    "gateway_py",
    address="10.0.0.1:8443",
    remote_network_id=remote_network.id,
    x509_ca_id=tls_ca.id,
    ssh_ca_id=ssh_ca.id,
)

# SSH Resource reachable through the Gateway.
tg.TwingateSSHResource(
    "ssh_resource_py",
    name="Bastion SSH PY",
    address="bastion.internal.example.com",
    remote_network_id=remote_network.id,
    gateway_id=gateway.id,
    access_groups=[
        {
            "group_id": tg_group.id,
        },
    ],
    # Service accounts can be granted access to PAM resources as of provider
    # v5.3.0, alongside groups rather than instead of them.
    access_services=[
        {
            "service_account_id": service_account.id,
        },
    ],
    # Downstream/upstream ports (provider v5.1.0). Both default to 22 when
    # omitted; removing a block resets that side back to 22.
    downstream={"port": 2222},
    upstream={"port": 22},
)

# Web App Resource reachable through the Gateway (added in provider v5).
# Wildcard FQDNs like *.wiki.internal.example.com are accepted as of provider
# v5.3.1.
web_app_resource = tg.TwingateWebAppResource(
    "web_app_resource_py",
    name="Internal Wiki PY",
    address="*.wiki.internal.example.com",
    remote_network_id=remote_network.id,
    gateway_id=gateway.id,
    upstream={
        "port": 8443,
    },
    downstream={
        "port": 443,
    },
    access_groups=[
        {
            "group_id": tg_group.id,
        },
    ],
    access_services=[
        {
            "service_account_id": service_account.id,
        },
        {
            "service_account_id": service_account2.id,
        },
    ],
    # is_authoritative (provider v5.3.0) decides what happens to access granted
    # outside Pulumi. Left at its default of True, anything granted in the Admin
    # console is revoked on the next update. Set it to False to manage only the
    # access listed here and leave the rest alone.
    is_authoritative=True,
)

# Kubernetes Resource reachable through the Gateway, granting access to a
# service account only - no groups at all.
#
# in_cluster=True means the Gateway uses its own in-cluster credentials, which
# requires the in-cluster API address. Set it to False instead and the
# bearer_token_file and ca_file arguments become required.
k8s_resource = tg.TwingateKubernetesResource(
    "k8s_resource_py",
    name="Cluster API PY",
    address="kubernetes.default.svc.cluster.local",
    remote_network_id=remote_network.id,
    gateway_id=gateway.id,
    in_cluster=True,
    access_services=[
        {
            "service_account_id": service_account.id,
        },
    ],
    # Access granted elsewhere is left in place.
    is_authoritative=False,
)

pulumi.export("gateway_id", gateway.id)
pulumi.export("web_app_resource_id", web_app_resource.id)
pulumi.export("k8s_resource_id", k8s_resource.id)

# ---------------------------------------------------------------------------
# Twingate User
# ---------------------------------------------------------------------------
example_user = tg.TwingateUser(
    "example_user_py",
    email="example.user.py@example.com",
    first_name="Example",
    last_name="User",
    role="MEMBER",
    is_active=True,
    send_invite=False,
)

# ---------------------------------------------------------------------------
# Connector tokens — bake into a deployment (EC2 user_data, Helm values, ...)
# ---------------------------------------------------------------------------
connector_tokens = tg.TwingateConnectorTokens(
    "connector_tokens_py",
    connector_id=tggcp_connector.id,
)
pulumi.export("connector_access_token", pulumi.Output.secret(connector_tokens.access_token))
pulumi.export("connector_refresh_token", pulumi.Output.secret(connector_tokens.refresh_token))

# ---------------------------------------------------------------------------
# Look up a Security Policy by name and apply it to a group access block.
# ---------------------------------------------------------------------------
default_policy = tg.get_twingate_security_policy(name="Default Policy")

policy_resource = tg.TwingateResource(
    "policy_resource_py",
    name="Policy-bound Resource PY",
    address="policy-app.example.com",
    remote_network_id=remote_network.id,
    access_groups=[
        {
            "group_id": tg_group.id,
            "security_policy_id": default_policy.id,
        }
    ],
)

# ---------------------------------------------------------------------------
# Standalone access grant (provider v5.3.1)
# ---------------------------------------------------------------------------
# TwingateResourceAccess grants one Group access to a Resource from outside the
# Resource's own definition, so access can be managed in a separate place
# (another stack or module) from the Resource itself. The Resource must set
# is_authoritative=False, or its next update revokes this grant, and must not
# list the same Group in its own access_groups. The Kubernetes Resource above
# meets both.
k8s_resource_access = tg.TwingateResourceAccess(
    "k8s_resource_access_py",
    resource_id=k8s_resource.id,
    group_id=tg_group2.id,
    security_policy_id=default_policy.id,
    access_policies=[
        {
            "mode": "AUTO_LOCK",
            "approval_mode": "AUTOMATIC",
            "duration": "30d",
        }
    ],
)
pulumi.export("k8s_resource_access_id", k8s_resource_access.id)
