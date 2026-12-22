# LC-252 approval

The user explicitly authorized standalone OpenSysML in place of Scryer
for Milestone 6 and delegated all approvals to the engineer decision agent.
[Linear decision context](https://linear.app/loopconnect/issue/LC-252#comment-eb575b24-f492-40ec-9bcf-03b26a14abfe).

The delegated engineering decision agent m6open approved
[docs/specs/LC-252/spec.md at 567623b030592663f6f7b0e1710925528a003af6](https://github.com/rabii-chaarani/syseng/blob/567623b030592663f6f7b0e1710925528a003af6/docs/specs/LC-252/spec.md)
for A1–A3 on dev 3440826ae03ae3736ef097208d3ff3b7c4bfbb72.
The decision permits a 300-second limit on resolved-model export only,
the private link check, tests and evidence. A cold standalone export
took 101 seconds. Keep all other validation deadlines and diagnostics.
Require real full-model evidence, negative controls and independent review.
No native, production or milestone acceptance is implied.

After [PC-13 reproduced a duplicate host route](https://linear.app/loopconnect/issue/LC-252#comment-7d813eaf-143a-4ba0-b561-99d9880a9bb0),
m6open confirmed that A2 covers the exact instance paths of all 23 outer
connections in the same approved revision. Preserve the declared routes in
system.sysml and broker.sysml as the expected wiring. A shared port
definition cannot identify which host instance is connected.
