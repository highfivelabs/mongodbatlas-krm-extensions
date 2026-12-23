#!/usr/bin/env python3
# Copyright 2026 High Five Labs
# SPDX-License-Identifier: Apache-2.0
"""Generate the manager's resource rules from the installed CRD bundle.

Only the verbs the reconciler uses: it watches and updates an object (its
finalizer is part of that update), updates its status, and reads a
Connection by name. It never patches, creates or deletes them.
"""

import sys
from collections import defaultdict
from pathlib import Path

import yaml

BEGIN = '# BEGIN generated CRD rules (hack/gen/rbac.py)\n'
END = '# END generated CRD rules\n'
SUFFIX = '.mongodbatlas.hfl.dev'
CONNECTION = ('core' + SUFFIX, 'Connection')


def format_rule(group, resources, verbs):
    return (
        f'- apiGroups: [{group}]\n'
        f'  resources: [{", ".join(resources)}]\n'
        f'  verbs: [{", ".join(verbs)}]\n'
    )


def writes_secrets(text):
    """Whether the role's own rules let the manager create and update any Secret."""
    verbs = set()
    for doc in yaml.safe_load_all(text):
        for rule in (doc or {}).get('rules') or []:
            if '' in rule['apiGroups'] and 'secrets' in rule['resources'] and not rule.get('resourceNames'):
                verbs.update(rule['verbs'])
    return {'create', 'update'} <= verbs


def rules_for_bundle(crd_dir, can_write_secrets):
    installed = yaml.safe_load((crd_dir / 'kustomization.yaml').read_text())
    groups = defaultdict(set)
    for resource in installed['resources']:
        spec = yaml.safe_load((crd_dir / resource).read_text())['spec']
        group, kind, plural = spec['group'], spec['names']['kind'], spec['names']['plural']
        if not group.endswith(SUFFIX):
            sys.exit(f'{resource}: group {group} is not under {SUFFIX}; the manager gets no access to it')
        if (group, kind) == CONNECTION:
            yield format_rule(group, [plural], ['get'])
            continue
        fields = spec['versions'][0]['schema']['openAPIV3Schema']['properties']['spec']['properties']
        if 'writeSecretRef' in fields and not can_write_secrets:
            # Its create answers keys only once: without the Secret they are
            # lost. The manager needs list and watch to start. Without get,
            # each reconcile is refused at its first read, before any call
            # to the vendor, whether or not the object has a finalizer.
            yield f'# {kind}: watched only, as it saves new keys in a Secret, which this role may not write.\n'
            yield format_rule(group, [plural], ['list', 'watch'])
            continue
        groups[group].add(plural)
    for group, plurals in sorted(groups.items()):
        yield format_rule(group, sorted(plurals), ['get', 'list', 'watch', 'update'])
        yield format_rule(group, [p + '/status' for p in sorted(plurals)], ['update'])


def main(root):
    path = root / 'config' / 'rbac' / 'rbac.yaml'
    text = path.read_text()
    before, rules = text.split(BEGIN)
    _, after = rules.split(END)
    generated = ''.join(rules_for_bundle(root / 'config' / 'crds', writes_secrets(before + after)))
    path.write_text(before + BEGIN + generated + END + after)


if __name__ == '__main__':
    main(Path(sys.argv[1]))
