# Role paths

A role path is an ordered list of labs towards one kind of job. `refault list --role <role>` shows it with your progress, and `refault interview --role <role> --level <level>` practises its interview. The paths themselves are in [`interviews/roles.json`](../interviews/roles.json).

The lists of skills below say what these labs practise and what they leave out. They are not a syllabus for the job, and passing a path does not say that anybody would hire you.

## DevOps Engineer (`devops`)

| Lab | What it practises |
| --- | --- |
| `tills-offline-at-midnight` | TLS certificates and renewal |
| `worse-after-every-deploy` | Ansible that is safe to run again |
| `new-version-never-arrives` | Kubernetes rollouts and memory limits |
| `backups-that-never-ran` | PostgreSQL backup, restore and alerting |
| `disk-that-filled-itself` | Disk space, jobs and shell |
| `a-small-tidy-up` | Reading an OpenTofu plan and protecting data |
| `the-fix-that-came-undone` | GitOps with Argo CD and emergency changes |
| `down-at-every-sale` | Kubernetes health checks under load |

**Covered:** containers, Kubernetes releases and health checks, infrastructure as code, configuration management, GitOps, certificates, backups, shell.

**Missing:** building a CI pipeline, cloud provider services and their permissions, secrets management, networking between hosts, build and artifact supply chain, cost.

## Site Reliability Engineer (`sre`)

| Lab | What it practises |
| --- | --- |
| `disk-that-filled-itself` | Finding what fills a disk and warning in time |
| `backups-that-never-ran` | Proving a restore and watching for missing data |
| `small-transactions-empty-pool` | Database connections under load |
| `retries-that-made-it-worse` | Retry storms and recovery |
| `down-at-every-sale` | Restarts that turn slowness into an outage |
| `the-queue-that-never-shrinks` | Kafka consumers, lag and repeated work |
| `the-rollback-made-it-worse` | Restoring service before repairing the cause |
| `orders-missing-after-the-switch` | Failover, two writers and reconciliation |

**Covered:** diagnosing live failures, overload and dependencies, data safety, queues, failover, alerting on what users lose.

**Missing:** service level objectives and error budgets, capacity planning, running an incident with several people, distributed tracing, Linux kernel and network diagnosis.

## Platform Engineer (`platform`)

| Lab | What it practises |
| --- | --- |
| `worse-after-every-deploy` | Automation that converges |
| `new-version-never-arrives` | A release step that tells the truth |
| `a-small-tidy-up` | A guard on the way changes are applied |
| `the-fix-that-came-undone` | Delivery from Git, and its emergency route |
| `down-at-every-sale` | Health check defaults that do not backfire |
| `everyone-signed-out` | A shared sign-in service and its housekeeping |
| `the-rollback-made-it-worse` | Releases and rollbacks that are checked |
| `the-address-book-went-blank` | What automation must refuse to do |

**Covered:** shared delivery paths, guard rails in automation, Kubernetes and GitOps behaviour, identity keys.

**Missing:** designing a developer platform as a product, multi-tenancy and quotas, admission policies, service mesh, secrets management, cost per team.

## Voice/VoIP Engineer (`voice`)

| Lab | What it practises |
| --- | --- |
| `cut-off-in-mid-sentence` | Reading SIP traces and the route of a call through a proxy |

**Too few labs:** one lab does not prepare anybody for this role. Nothing unrelated was added to fill the path.

**Covered:** SIP call setup and teardown, `Record-Route`, one kind of dropped call.

**Missing:** audio (RTP, codecs, one-way audio, quality), NAT traversal, registration and authentication, session border controllers, call routing and dial plans, TLS and SRTP, billing records, capacity of a voice platform.

## Solutions Architect (`architect`)

| Lab | What it practises |
| --- | --- |
| `retries-that-made-it-worse` | What a client owes a service it depends on |
| `same-message-three-times` | Accepting events that arrive more than once |
| `everyone-signed-out` | One point of trust and how to change it safely |
| `the-address-book-went-blank` | A system that repairs itself without harm |
| `orders-missing-after-the-switch` | Choosing between availability and lost writes |

**Covered:** trade-offs under failure, delivery guarantees, key rotation, consistency across sites. The design review round is where most of this is practised.

**Missing:** gathering requirements from a customer, estimating cost, choosing between cloud services, migration planning, security and compliance review, presenting to people who do not build software.
