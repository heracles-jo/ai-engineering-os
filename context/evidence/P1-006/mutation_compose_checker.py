"""Take one condition at a time out of scripts/compose.py, in a scratch copy
of the two scripts and the Compose file, and run the copy's
scripts/compose_test.py. Nothing in the checkout is changed. A change the
tests still pass with is a survivor: the check could lose that condition and `make check`
would not say so. The first part is written by hand: the ones the reviews
found surviving are in it. The second exempts one key of one service from
the comparison, in the file as written and in each rendering (without a
profile, with the operator's): every key of every service, each way. The
last takes away what keeps a failing test of the suite itself from printing
text of a changed compose.yaml (scripts/compose_test.py is changed there).

Most changes are run against the tests that are quick (FAST: since the
seventh round every class but TheWholeGate, whose renderings are of the
committed file only). The ones
about what reaches Compose and what is repeated of it are run against all
tests, and three against TheWholeGate alone (the test that runs both
commands of make compose-check on a copy with a changed file). Run from the repository root:
    python3 -I context/evidence/P1-006/mutation_compose_checker.py"""
import concurrent.futures, importlib.util, os, pathlib, shutil, subprocess, sys, tempfile

sys.dont_write_bytecode = True
FILE, SUITE = pathlib.Path('scripts/compose.py'), pathlib.Path('scripts/compose_test.py')
spec = importlib.util.spec_from_file_location('compose', FILE)
compose = importlib.util.module_from_spec(spec)
spec.loader.exec_module(compose)

FAST = ['Written', 'Diagnostics', 'NothingStartsFromARefusedFile', 'Deploy', 'TheDevelopmentDirectory', 'Names',
        'WithoutCompose', 'Rendered']
LOOP = '        for key, (read, absent) in compared.items():\n'
BY_HAND = [
    # what the allowlist holds
    ('a service that is not there is not reported', "        problems.append(f'{name}: the service is not there')", '        pass'),
    ('a service nobody listed is not reported', '    if set(services) - expected:', '    if False:'),
    ('a key nobody listed is not reported', "            problems.append(f'{what}: {named(key)} is not on the allowlist')", '            pass'),
    ('a top-level key nobody listed is allowed', "('services', 'networks', 'volumes') + (('name',) if rendered else ())",
     "tuple(model) if isinstance(model, dict) else ()"),
    ('the project name is not compared', "    if rendered and top.get('name') != rendered['project']:", '    if False:'),
    ('the rendering is not held to the allowlist',
     "    return compose_problems(model, str(base), dict(project=project, env=env, profiles=profiles))",
     '    return []'),
    ('only the rendering without a profile is looked at', 'COMBINATIONS = ([], *([profile] for profile in PROFILES))', 'COMBINATIONS = ([],)'),
    ('only the rendering with the operator is looked at', 'COMBINATIONS = ([], *([profile] for profile in PROFILES))',
     'COMBINATIONS = (*([profile] for profile in PROFILES),)'),
    ('a model nobody thought of is an exception', '    except Exception as surprised:', '    except ZeroDivisionError as surprised:'),
    # networks and volumes
    ('network: internal is not compared', "network.get('internal', False) is not internal or ", ''),
    ('network: an address plan is allowed', "network.get('ipam') or ", ''),
    ('network: driver options are allowed', "network.get('driver_opts')\n              or ", '\n              False or '),
    ('network: any driver is allowed', "network.get('driver', 'bridge') != 'bridge' or ", ''),
    ('network: an outside network is allowed', "network.get('external')\n", 'False\n'),
    ('network: its name is not compared',
     "              or network.get('name', None if not rendered else '') != (f'{rendered[\"project\"]}_{name}' if rendered else None)):", '):'),
    ('network: one that is not there is not reported', "        if name not in networks:\n", '        if False:\n'),
    ('network: a key nobody listed is allowed', "('name', 'internal', 'ipam', 'driver', 'driver_opts', 'external'))",
     "tuple(networks.get(name) or {}))"),
    ('network: one nobody listed is allowed', "    networks = keys('networks', top.get('networks') or {}, NETWORKS)",
     "    networks = top.get('networks') or {}"),
    ('volume: options are allowed', "volumes.get(name) or {}, ('name',))", "volumes.get(name) or {}, ('name', 'driver_opts', 'external'))"),
    ('volume: its name is not compared', "        if name not in volumes or volume.get('name', None if not rendered else '') != (\n"
     "                f'{rendered[\"project\"]}_{name}' if rendered else None):", '        if name not in volumes:'),
    ('volume: one nobody listed is allowed', "    volumes = keys('volumes', top.get('volumes') or {}, VOLUMES)", "    volumes = top.get('volumes') or {}"),
    # the forms a value may have
    ('port: host mode is read as ingress', "port.get('mode', 'ingress') == 'ingress' and ", ''),
    ('port: udp is read as tcp', " and port.get('protocol', 'tcp') == 'tcp'", ''),
    ('port: a key nobody listed is allowed', "not set(port) - {'mode', 'host_ip', 'target', 'published', 'protocol'}", 'True'),
    ('mount: a bind option is allowed', "(mount.get('bind') or {}) in ({}, {'create_host_path': True}) and ", ''),
    ('mount: a volume option is allowed', " and not mount.get('volume')", ''),
    ('mount: a key nobody listed is allowed', "not set(mount) - {'type', 'source', 'target', 'read_only', 'bind', 'volume'}", 'True'),
    ('mount: a third field is not read', "            if len(parts) != 3 or parts[2] not in ('ro', 'rw'):",
     "            if len(parts) < 3:"),
    # the fourth reviews: a path is compared as text, a variable is looked for on its own account
    ('mount: a path as written is normalized before it is compared (M11)',
     "            found.append((kind, parts[0], parts[1], parts[2] == 'ro'))",
     "            found.append((kind, os.path.normpath(parts[0]) if parts[0][:1] == '.' else parts[0], parts[1], parts[2] == 'ro'))"),
    ('mount: a rendered path is normalized before it is compared (M11)',
     "            found.append((mount.get('type'), mount.get('source'), mount.get('target'), mount.get('read_only', False)))",
     "            found.append((mount.get('type'), os.path.normpath(str(mount.get('source'))), mount.get('target'), mount.get('read_only', False)))"),
    ('a variable the allowlist does not have is not looked for (M11)', '            if stray_dollar(part):', '            if False:'),
    ('a variable in any form passes for one of the five (M11)', "VARIABLE.sub('', value).replace('$$', '')",
     "re.sub(r'\\$\\{(%s)[^}]*\\}' % '|'.join(VARIABLES), '', value).replace('$$', '')"),
    ('dependency: restart is allowed (L23)', "                or how.get('required', True) is not True or how.get('restart')):",
     "                or how.get('required', True) is not True):"),
    # the fourth reviews: what the reader takes
    ('the reader takes any character (A1)', "    if other:\n        raise SystemExit(f'compose.yaml:{text.count(chr(10), 0, other.start()) + 1}",
     "    if False:\n        raise SystemExit(f'compose.yaml:{text.count(chr(10), 0, other.start()) + 1}"),
    ('the file is read with its carriage returns made line feeds (A1)', "        text = data.decode('utf-8')\n",
     "        text = data.decode('utf-8').replace('\\r\\n', '\\n').replace('\\r', '\\n')\n"),
    ('the reader takes a line after any white space for a comment (A1)',
     "    other = re.search('[^\\n -~]', text)\n", "    other, text = None, text.replace(chr(0xa0), ' ').replace(chr(0x3000), ' ')\n"),
    ('the reader takes a key that is given twice, the last value (A2, A3)',
     "            if line.group(1) in own:\n", "            if False:\n"),
    ('the reader names the key that is given twice (M10 C, A2)', "fail(number, 'a key is given twice')",
     "fail(number, f'{line.group(1)} is given twice')"),
    ('the reader takes a blank line in a folded scalar (A3)',
     "                if rows[j][0] != number + j - i or rows[j][1] != rows[i + 1][1]:", "                if rows[j][1] != rows[i + 1][1]:"),
    ('the reader follows nesting however deep (L24, A2)', '            if indent > DEEPEST:', '            if False:'),
    ('the reader converts a number however long (L24)', "r'-?(0|[1-9][0-9]{0,8})'", "r'-?(0|[1-9][0-9]*)'"),
    ('a text the reader trips on is an exception (L24, A2)',
     '    except Exception as failed:     # a text the reader did not expect', '    except ZeroDivisionError as failed:     # a text the reader did not expect'),
    ('a rendering nested too deep is a traceback (L24, A2, after the fourth fix)',
     '    except RecursionError:      # a model nested deeper', '    except ZeroDivisionError:      # a model nested deeper'),
    ('the check passes whatever the problems are (A3)',
     "    if problems:\n        raise SystemExit('FAIL deploy/compose/compose.yaml is not",
     "    if False:\n        raise SystemExit('FAIL deploy/compose/compose.yaml is not"),
    ('network attachment: options are allowed', "        if any(options is not None for options in value.values()):", '        if False:'),
    ('dependency: options are allowed', "        if (not isinstance(how, dict) or set(how) - {'condition', 'required', 'restart'}\n"
     "                or how.get('required', True) is not True or how.get('restart')):", '        if not isinstance(how, dict):'),
    ('probe: a key nobody listed is allowed', "    if not isinstance(value, dict) or set(value) - {'test', 'retries', *times}:",
     '    if not isinstance(value, dict):'),
    ('time: digits of any script are read', "'(?:([0-9]{1,6})h)?(?:([0-9]{1,6})m)?(?:([0-9]{1,6})s)?'", r"r'(?:(\d{1,6})h)?(?:(\d{1,6})m)?(?:(\d{1,6})s)?'"),
    # nothing starts from a refused file
    ('up starts from a refused file', "        built()\n        self.accepted()     # nothing is made", "        built()\n        # nothing is made"),
    # The operator is run through compose(), which checks the file first: taking that check out is below (M12).
    ('up and the operator do not look at what Compose renders (M11, A1)',
     '    return problems or rendering_problems(data, base, project, env)', '    return problems'),
    ('up and the operator look at the rendering in the environment of the check, not their own (M11)',
     "        problems = accepted_problems(data, str(COMPOSE_FILE.parent), self.project,\n"
     "                                     {name: self.env[name] for name in VARIABLES})",
     "        problems = accepted_problems(data, str(COMPOSE_FILE.parent), 'aeos-check', RENDER_ENV)"),
    ('the operator is run with an owner URL that others can read (A3)', "        private(self.root / 'owner-url')\n", ''),
    # the rendering is not optional
    ('without docker compose the check passes', "    if version is None or version.returncode:\n",
     "    if version is None or version.returncode:\n        return problems, 'not checked'\n"),
    ('--file-only is allowed in CI', "    if file_only and (os.environ.get('CI') or os.environ.get('GITHUB_ACTIONS')):", '    if False:'),
    ('--file-only is allowed where only GITHUB_ACTIONS is set', "(os.environ.get('CI') or os.environ.get('GITHUB_ACTIONS'))", "os.environ.get('CI')"),
    # what a diagnostic may hold
    ('a problem repeats the value it refused', "f'(SERVICES[{name!r}] in scripts/compose.py)')", "f'(SERVICES[{name!r}] in scripts/compose.py): {got!r}')"),
    ('a problem repeats any key', "isinstance(key, str) and key in WORDS", 'isinstance(key, str)'),
    ('the reader repeats the scalar it refused', "fail(number, 'a plain scalar this does not read')", "fail(number, f'a plain scalar this does not read: {s!r}')"),
    ('quiet keeps the values of the environment', '            if len(part) >= 8:', '            if False:'),
    ('quiet misses a value that repr or JSON escaped',
     "for form in {part, repr(part)[1:-1], json.dumps(part)[1:-1],\n                                                    json.dumps(part, ensure_ascii=False)[1:-1]}]",
     'for form in {part}]'),
    ('quiet misses a value that JSON wrote without \\u escapes (L22)',
     "json.dumps(part)[1:-1],\n                                                    json.dumps(part, ensure_ascii=False)[1:-1]}]", 'json.dumps(part)[1:-1]}]'),
    ('quiet misses a value of several lines that comes a line at a time (L22)', 'for line in {value, *value.splitlines()} for form',
     'for line in {value} for form'),
    ('quiet does not know what only the child was given (L22)', '[*os.environ.items(), *(more or {}).items()]', 'os.environ.items()'),
    ('a subprocess is shown without what it was given being looked for (L22)', "quiet(line.rstrip('\\r\\n'), 500, more=env)",
     "quiet(line.rstrip('\\r\\n'), 500)"),
    ('the command that failed is named as it is (A3)',
     "raise SystemExit(quiet(f'Stopped: exit status {failed.returncode} from: ' + ' '.join(map(str, failed.cmd)), 600))",
     "raise SystemExit(f'Stopped: exit status {failed.returncode} from: ' + ' '.join(map(str, failed.cmd)))"),
    ('what docker says of the volume is shown as it is (A3)', '+ quiet(listed.stderr.strip(), 400))', '+ listed.stderr.strip())'),
    ('what openssl says is shown as it is (A3)', 'quiet(made.stderr, 600, end=True))', 'made.stderr)'),
    ('what is said of the running containers is shown as it is (A3)', "problems.append(quiet('running ' + what, 900))", "problems.append('running ' + what)"),
    ('quiet keeps control characters', "char == '\\n' or char.isprintable() else '?'", "True else '?'"),
    ('quiet has no limit', '    if len(text) > limit:', '    if False:'),
    ('a subprocess is shown as it speaks', "sys.stderr.write(quiet(line.rstrip('\\r\\n'), 500, more=env).rstrip() + '\\n')", "sys.stderr.write(line)"),
    ('compose is run with its stderr passed on', '        return call([*self.given(\'-\'), *args], env=self.env, input=data)',
     '        return sp.run([*self.given(\'-\'), *args], env=self.env, input=data, stdout=sp.PIPE, check=True).stdout.decode()'),
    # the fifth reviews (M12): compose is given only a file the allowlist accepted, a teardown too
    ('compose is run without the file being checked (M12)', '        data = self.accepted()\n        return call(',
     '        data = file_bytes()\n        return call('),
    ('psql is run without the file being checked (M12)', '        data = self.accepted()\n        # stdin carries', '        data = file_bytes()\n        # stdin carries'),
    # the seventh reviews (M12): what Compose reads is the bytes that were checked
    ('Compose reads compose.yaml itself, not the bytes that were checked (M12)',
     '        return call([*self.given(\'-\'), *args], env=self.env, input=data)',
     '        return call([*self.given(str(COMPOSE_FILE)), *args], env=self.env)'),
    ('the rendering is of the file read again, not of the bytes checked as written (M12)',
     '        problems = accepted_problems(data, str(COMPOSE_FILE.parent), self.project,',
     '        problems = accepted_problems(file_bytes(), str(COMPOSE_FILE.parent), self.project,'),
    ('psql reads compose.yaml itself, not the bytes that were checked (M12)', "            sp.run([*self.given(copy.name), 'exec',",
     "            sp.run([*self.given(str(COMPOSE_FILE)), 'exec',"),
    ('the copy psql reads is readable by others (M12)', '            copy.flush()\n', '            copy.flush()\n            os.chmod(copy.name, 0o644)\n'),
    ('a command is not told where relative paths begin (M12)', "        return [*self.cmd, '--project-directory', str(COMPOSE_FILE.parent), '-f', file]",
     "        return [*self.cmd, '-f', file]"),
    ('the rendering is not told where relative paths begin (M12)', "'-f', '-', '--project-directory', str(base),", "'-f', '-',"),
    ('a smoke is taken down although nothing was started (M12)', "    if not (stack.root / 'prepared').exists():\n        return None",
     "    if False:\n        return None"),
    ("the teardown's failure takes the place of the smoke's (M12)", "                if left:\n                    sys.stderr.write(left + '\\n')\n                raise",
     "                if left:\n                    raise SystemExit(left)\n                raise"),
    ('a teardown that fails after a smoke that passed passes (M12)', '            left = take_down(stack)\n            if left:\n                raise SystemExit(left)\n',
     '            left = take_down(stack)\n'),
    # the fifth reviews (M13): no more of the input is read than the reader reads
    ('the reader reads a text however long (M13)', '    if len(text) > LARGEST:', '    if False:'),
    ('the file is read whole however long (M13)', '        return source.read(LARGEST + 1)', '        return source.read()'),
    # the seventh reviews (M18, M13): anchors, aliases and merges are refused whole
    ('an anchor or an alias is read as a plain scalar would be (M18)', "        if rest[:1] in ('&', '*'):\n", '        if False:\n'),
    ('a merge is read as any other key would be (M18)', "            if rows[i][2].startswith('<<'):", '            if False:'),
    # The bounds on the rendering went with bounded() in the sixth round: Compose is given only what was read as the allowlist says.
    # the fifth reviews (M14): the development directory is a path Python and Compose read alike
    ('the development directory is what abspath makes of it (M14)', '    root = dev_dir()\n',
     "    root = Path(os.path.abspath(os.environ.get('AEOS_DEV_DIR', str(Path.home() / '.aeos-dev'))))\n"),
    ('the development directory may have . and .. segments (M14)', " or {'.', '..'} & set(path.split('/'))", ''),
    ('the development directory may have empty segments (M14)', "re.fullmatch('(/[^/\\0]+)+', path)", "re.fullmatch('(/[^\\0]*)+', path)"),
    # the fifth reviews (L22, L27, L29, N2)
    ('quiet looks for one value of a name only (L22)', '[*os.environ.items(), *(more or {}).items()]', 'dict(os.environ, **(more or {})).items()'),
    ('a line is trimmed before it is looked through (L22)', "quiet(line.rstrip('\\r\\n'), 500, more=env).rstrip()", 'quiet(line.rstrip(), 500, more=env)'),
    ('quiet does not look for a value without the white space at its ends (L22)', 'for form in (line, line.strip())', 'for form in (line,)'),
    ('an escape in a double-quoted scalar is read (L27)', "            if '\\\\' in s:", '            if False:'),
    ('a NUL passes for a variable (L27)', "    if '\\0' in text:", '    if False:'),
    ('a key with no value is taken for an absent one (L27)', '            if not rendered and key in service and service[key] is None:', '            if False:'),
    ('dependency: an option nobody listed is allowed (L29)', "set(how) - {'condition', 'required', 'restart'}\n                or ", ''),
    ('volume: one that is not declared is not reported (L29)', '        if name not in volumes or volume.get(', '        if volume.get('),
    ('up and the operator look only at the rendering without a profile (L29)',
     '    return problems or rendering_problems(data, base, project, env)',
     "    return problems or [problem for problem in rendering_problems(data, base, project, env)"
     " if not problem.startswith('rendered --profile')]"),
    ('the reader takes DEL (N2)', "re.search('[^\\n -~]', text)", "re.search('[^\\n -\\x7f]', text)"),
    # the sixth reviews
    ('the suite deploys as root and root is let deploy (H1, D1, Y23)', "    if not os.getuid():         # before anything",
     "    if False:         # before anything"),
    ('AEOS_DEV_DIR set to nothing is the default deployment (M14)', "os.environ.get('AEOS_DEV_DIR', str(Path.home() / '.aeos-dev'))",
     "(os.environ.get('AEOS_DEV_DIR') or str(Path.home() / '.aeos-dev'))"),
    ('quiet hides one value after another, so an overlapping one stays (L22)',
     "    spans = sorted((at, at + len(form), name) for form, name in known\n                   for at in (m.start() for m in re.finditer('(?=' + re.escape(form) + ')', text)))\n    hidden, at = [], 0\n    for start, stop, name in spans:\n        if start >= at:\n            hidden += [text[at:start], f'<{name}>']\n        at = max(at, stop)\n    text = ''.join(hidden) + text[at:]\n",
     "    for form, name in sorted(known, key=lambda item: (-len(item[0]), item)):\n        text = text.replace(form, f'<{name}>')\n"),
    ('quiet prints the end of a longer value after a shorter one inside it (E3 Z1, L37)', '        at = max(at, stop)', '        at = stop'),
    ('quiet looks for a value again only where the last one ended (L22)', "re.finditer('(?=' + re.escape(form) + ')', text)",
     're.finditer(re.escape(form), text)'),
    ('the teardown that failed is told a Compose command that cannot run (M16, D4)', "(docker ps -a --filter label=com.docker.compose.project={stack.project} lists the containers)'",
     "(run docker compose -f deploy/compose/compose.yaml -p {stack.project} down --volumes)'"),
    ('a file refused as written is given to docker compose (M13)', '    if problems:        # Compose is given only', '    if False:        # Compose is given only'),
    # the seventh reviews
    ('a file refused as written is rendered before up, the operator or a teardown refuses it (L37, M13)',
     '    return problems or rendering_problems(data, base, project, env)',
     '    rendered = rendering_problems(data, base, project, env)\n    return problems or rendered'),
    ('the teardown that failed does not say how to find the containers (L37)',
     "f'(docker ps -a --filter label=com.docker.compose.project={stack.project} lists the containers)')", "f'')"),
    ('the teardown that failed does not name the project (E3 Z12)', "f'The smoke deployment {stack.project} was not removed",
     "f'The smoke deployment was not removed"),
    ('root is looked at after the binary and the Docker endpoint (L38)',
     ("    if not os.getuid():         # before anything is looked at or asked of docker\n        raise SystemExit('Use a non-root account.')\n",
      "        raise SystemExit('Local Docker socket required.')\n"),
     ('', "        raise SystemExit('Local Docker socket required.')\n    if not os.getuid():\n        raise SystemExit('Use a non-root account.')\n")),
    # the seventh reviews (E1, L38): the development directory
    ('private() does not look at the owner (E1, L38)', ' or info.st_uid != os.getuid()', ''),
    ('private() follows a link (E1)', 'path.is_symlink() or ', ''),
    ('private() does not look at the mode (E1)', ' or info.st_mode & 0o077', ''),
    ('private() does not look at the kind (E1)', '\n            or not (path.is_dir() if directory else path.is_file())', ''),
    ('the development directory is not looked at (E1)', '        private(root, directory=True)\n', ''),
    ('the project file is not looked at (E1)', "        private(root / 'project')\n", ''),
    ('the key files are not looked at (E1)', '            private(self.root / name)\n', '            pass\n'),
    ('any project ID is taken (E1)', "        if not re.fullmatch('aeos-[0-9a-f]{24}', self.project):", '        if False:'),
    ('a project ID with more around it is taken (E1)', "re.fullmatch('aeos-[0-9a-f]{24}', self.project)", "re.search('aeos-[0-9a-f]{24}', self.project)"),
    ('a Docker endpoint that is not a local socket is used (E1)', "    if not endpoint.startswith('unix://'):", '    if False:'),
    ('a development directory in a Git worktree is used (E1)',
     "        if any((d / '.git').exists() or d.name == '.git' for d in (resolved, *resolved.parents)):", '        if False:'),
    ('a directory with something in it is initialized (E1)', '            if list(root.iterdir()):', '            if False:'),
]
ALL_TESTS = [
    ('docker is given the whole environment',
     '    return dict({name: os.environ[name] for name in DOCKER_ENV if name in os.environ}, **more)', '    return dict(os.environ, **more)'),
    ('compose config is given the whole environment', "env=docker_env(**env), input=data, stdout=sp.PIPE, stderr=sp.DEVNULL",
     "env=dict(os.environ, **env), input=data, stdout=sp.PIPE, stderr=sp.DEVNULL"),
    # Two changes: what Compose says is kept with what it prints, and repeated.
    ('what compose says of a file it refused is repeated (M10 A, B)',
     ("stdout=sp.PIPE, stderr=sp.DEVNULL)\n    except OSError", "'not repeated, because it can quote the file')"),
     ("stdout=sp.PIPE, stderr=sp.STDOUT)\n    except OSError", "'not repeated, because it can quote the file: ' + made.stdout.decode())")),
    ('what compose config says goes to the stderr this script was given (L37)', "stdout=sp.PIPE, stderr=sp.DEVNULL)\n    except OSError",
     "stdout=sp.PIPE)\n    except OSError"),
]
# Run against TheWholeGate alone: both commands of make compose-check on a copy with a changed file must show it.
GATE = [
    # The gate's files are all refused as written, and since the sixth round such a file is not given to
    # Compose (check_problems): what Compose says is kept and repeated is the unit test's to see (ALL_TESTS).
    ('the gate: the reader names the key that is given twice (M10 C, A2)', "fail(number, 'a key is given twice')",
     "fail(number, f'{line.group(1)} is given twice')"),
    ('the gate: the check passes whatever the problems are (A3)',
     "    if problems:\n        raise SystemExit('FAIL deploy/compose/compose.yaml is not",
     "    if False:\n        raise SystemExit('FAIL deploy/compose/compose.yaml is not"),
]
# What keeps a failing test of the suite from printing text of a changed file: taken out of scripts/compose_test.py.
HYGIENE = [
    ('a failed assertion of the suite prints the values it compared (M10 A)',
     "        return msg or 'the values that were compared are not printed: see the line above'",
     '        return super()._formatMessage(msg, standardMsg)'),
    ('an error in the suite prints what the exception says (M10 A)',
     "        return RuntimeError, RuntimeError(f'{kind.__name__} (what it said is not printed: it can quote the file)'), trace",
     '        return err'),
    ('a failure of the suite keeps the error it was raised in (M10 A)', '            return kind, Said(str(value)), trace', '            return err'),
    ('any AssertionError is printed with its message: of mock, of a bare assert (M10, fifth review)', '        if type(value) is Said:',
     '        if isinstance(value, AssertionError):'),
    ('mutated() names the text it looks for, which can be text of the file (M10, fifth review)',
     "        raise Said('a text a table looks for is not in compose.yaml exactly once",
     "        raise Said(repr(old) + 'a text a table looks for is not in compose.yaml exactly once"),
    ('a test is named after a service only the file has (M10, fifth review)',
     "    for name in sorted(set(model['services']) & set(compose.SERVICES)):", "    for name in sorted(model['services']):"),
    ('the suite reads compose.yaml as UTF-8 at import, and stops there when it is not (L28)',
     "TEXT = compose.file_bytes().decode('utf-8', errors='replace')", "TEXT = compose.COMPOSE_FILE.read_text(encoding='utf-8')"),
    ('the suite stops at import when a block it looks for is not there (L28)',
     '    start = TEXT.find(first)\n', '    start = TEXT.index(first)\n'),
]
EXEMPT = [(f'{layer}: {name}: {key} is not compared', LOOP,
           LOOP + f'            if (rendered and rendered["profiles"], name, key) == ({profiles}, {name!r}, {key!r}):\n                continue\n')
          for layer, profiles, names in (('written', None, sorted(compose.SERVICES)), ('rendered', [], ['control', 'db']),
                                         ('rendered --profile operator', ['operator'], sorted(compose.SERVICES)))
          for name in names
          for key in ('image', 'user', 'read_only', 'cap_drop', 'security_opt', 'tmpfs', 'working_dir', 'labels',
                      'environment', 'networks', 'depends_on', 'profiles', 'ports', 'volumes', 'entrypoint', 'command',
                      'healthcheck', 'stop_grace_period')]


def tests(root, *names):
    try:
        run = subprocess.run([sys.executable, '-I', 'scripts/compose_test.py', *names], cwd=root,
                             stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True, timeout=900)
    except subprocess.TimeoutExpired:       # counted as a survivor: a change must make a test fail, not hang
        return 0, [], 'timed out after 900 seconds'
    failed = sorted({line.split()[1] for line in run.stdout.splitlines() if line.startswith(('FAIL: ', 'ERROR: '))})
    return run.returncode, failed, run.stdout


def changed(job):
    """The tests' verdict on a copy with one change made."""
    path, name, old, new, names = job
    with tempfile.TemporaryDirectory() as tmp:
        root = pathlib.Path(tmp).resolve() / 'checkout'
        for part in (FILE, SUITE, pathlib.Path('deploy/compose/compose.yaml')):
            (root / part).parent.mkdir(parents=True, exist_ok=True)
            shutil.copy(part, root / part)
        text = (root / path).read_text(encoding='utf-8')
        for one, other in zip(*((old, new) if isinstance(old, tuple) else ((old,), (new,)))):
            text = text.replace(one, other)
        (root / path).write_text(text, encoding='utf-8')
        return tests(root, *names)


ONLY = sys.argv[1:]       # run only the changes whose name holds one of these words
GROUPS = ((FILE, BY_HAND, FAST), (FILE, ALL_TESTS, []), (FILE, GATE, ['TheWholeGate']), (FILE, EXEMPT, FAST),
          (SUITE, HYGIENE, ['Hygiene', 'Names', 'TheWholeGate']))
originals = {path: path.read_bytes() for path in (FILE, SUITE)}
jobs = []
for path, group, names in GROUPS:       # every change applies, before any is made
    for name, old, new in group:
        for one in (old if isinstance(old, tuple) else (old,)):
            assert originals[path].decode().count(one) == 1, (name, originals[path].decode().count(one))
        if not ONLY or any(word in name for word in ONLY):
            jobs.append((path, name, old, new, names))
survivors = 0
with concurrent.futures.ThreadPoolExecutor(min(6, os.cpu_count() or 1)) as pool:
    for (path, name, *_), (status, failed, out) in zip(jobs, pool.map(changed, jobs)):
        dead = status != 0 and bool(failed) and 'SyntaxError' not in out and 'IndentationError' not in out
        survivors += not dead
        print(f'{"KILLED  " if dead else "SURVIVED"}  {name}', flush=True)
        print(f'          compose_test.py exit {status}; failed: {", ".join(failed[:4]) or "-"}{" ..." if len(failed) > 4 else ""}', flush=True)
assert all(path.read_bytes() == original for path, original in originals.items())
status, failed, out = tests('.')
print(f'the checkout, which was not changed: compose_test.py exit {status}: {out.strip().splitlines()[-1]}')
print(f'{len(jobs)} changes to scripts/compose.py and scripts/compose_test.py, {survivors} survived')
sys.exit(1 if survivors or status else 0)
