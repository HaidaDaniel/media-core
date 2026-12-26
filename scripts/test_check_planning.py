"""Exercise worker and lifecycle permissions without changing any task."""
from pathlib import Path
import runpy
import unittest


planning = runpy.run_path(str(Path(__file__).with_name('check-planning.py')))
CARD = '.tasks/0123-example.md'
PROGRESS = 'docs/progress.md'
UPDATES = (f'APK manages {CARD}', f'Integration owner updates {PROGRESS}')


class EditScopeTests(unittest.TestCase):
    def errors(self, files, tags='docs, INTERACTIVE', updates=UPDATES):
        text = f'Tags: {tags}\n\n## Files allowed to edit\n\n'
        text += ''.join(f'- {path}\n' for path in files)
        text += '\n## Documentation updates\n\n'
        text += ''.join(f'- {line}\n' for line in updates)
        planning['ERRORS'].clear()
        planning['check_edit_scope']('0123', text, CARD)
        return planning['ERRORS'].copy()

    def test_exact_opt_in(self):
        self.assertFalse(self.errors(['docs/task-system.md']))
        for tags in ('docs', 'interactive', 'NONINTERACTIVE', 'INTERACTIVE-extra'):
            with self.subTest(tags=tags):
                self.assertTrue(self.errors(['docs/task-system.md'], tags))
                self.assertTrue(self.errors([CARD], tags))
                self.assertTrue(self.errors([PROGRESS], tags))
                self.assertFalse(self.errors([CARD, PROGRESS], tags, ()))

    def test_lifecycle_ownership(self):
        for updates in ((), UPDATES[:1], UPDATES[1:], UPDATES * 2,
                        ('APK manages .tasks/0124-other.md', UPDATES[1]),
                        (UPDATES[0], 'Integration owner updates README.md')):
            with self.subTest(updates=updates):
                self.assertTrue(self.errors(['README.md'], updates=updates))

    def test_worker_paths(self):
        for path in (CARD, '.tasks/0124-other.md', PROGRESS, './docs/progress.md',
                     '.git/config', '../README.md', '/etc/hosts', 'docs/*.md',
                     'docs/?.md', 'docs/[a].md', 'docs/{a,b}.md', 'docs//a.md', '.'):
            with self.subTest(path=path):
                self.assertTrue(self.errors([path]))

    def test_size_and_duplicates(self):
        paths = [f'docs/{i}.md' for i in range(65)]
        self.assertTrue(self.errors([]))
        self.assertTrue(self.errors(['README.md', 'README.md']))
        self.assertFalse(self.errors(paths[:64]))
        self.assertTrue(self.errors(paths))


if __name__ == '__main__':
    unittest.main()
