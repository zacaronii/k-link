"""Smoke tests for the offline simulator, with no instrument or server required.

Install Python's playwright package and set CHROMIUM to a Chromium executable
if it isn't /usr/bin/chromium. Run with python test_ui.py.
"""
import json
import os
import re
import unittest
from pathlib import Path

from playwright.sync_api import expect, sync_playwright

ROOT = Path(__file__).resolve().parent


def simulator(token='demo'):
    html = (ROOT / 'index.html').read_text(encoding='utf-8')
    for tag, filename in (('CSS', 'style.css'), ('CATALOG', 'commands.json'), ('JS', 'app.js')):
        html = html.replace('__' + tag + '__', (ROOT / filename).read_text(encoding='utf-8'))
    return html.replace('__TOKEN__', token)


class SimulatorTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.engine = sync_playwright().start()
        cls.browser = cls.engine.chromium.launch(
            executable_path=os.environ.get('CHROMIUM', '/usr/bin/chromium'), headless=True)

    @classmethod
    def tearDownClass(cls):
        cls.browser.close()
        cls.engine.stop()

    def setUp(self):
        self.page = self.browser.new_page(viewport={'width': 1190, 'height': 810})
        self.page.set_default_timeout(5000)
        self.errors = []
        self.page.on('pageerror', lambda error: self.errors.append(str(error)))
        self.page.on('request', lambda req: self.errors.append(req.url)
                     if req.url.startswith(('http:', 'https:')) else None)
        if self._testMethodName.startswith('test_bridge_'):
            self.page.evaluate('''() => {
                window.requests = [];
                window.records = [];
                const kept = ['logStart', 'logAppend', 'logEnd', 'history', 'openRecords'];
                window.linkRequest = async (key, r) => {
                    if(key !== 'mock-key') throw Error('Missing session token');
                    (kept.includes(r.Op) ? records : requests).push(r);
                };
            }''')
            self.page.set_content(simulator('mock-key'))
        else:
            self.page.set_content(simulator())
        self.at = self.page.locator
        self.tx = self.at('#log b.TX + span')
        self.rx = self.at('#log b.RX + span')

    def tearDown(self):
        self.page.close()
        self.assertEqual(self.errors, [])

    def connect(self):
        expect(self.at('#status')).to_contain_text('Simulator')
        expect(self.at('#mode')).to_be_disabled()
        expect(self.at('#read')).to_be_disabled()
        self.at('#connect').click()
        self.ready()
        expect(self.at('#status')).to_contain_text('Connected')
        expect(self.tx.last).to_have_text('VER')
        expect(self.rx.last).to_have_text('VER END 0')

    def ready(self):
        expect(self.at('#read')).to_be_enabled(timeout=8000)

    def read(self):
        self.at('#read').click()
        self.ready()
        expect(self.tx.last).to_have_text('REP 1')
        expect(self.rx.last).to_have_text('REP END 0')
        return self.offset()

    def offset(self):
        return int(self.at('#reading strong').inner_text())

    def tab(self, name):
        self.at(f'[data-tab="{name}"]').click()
        expect(self.at(f'[data-tab="{name}"]')).to_have_attribute('aria-pressed', 'true')

    def action(self, action, line, *, cancel=False, readback=False):
        before = self.tx.count()
        self.at(f'[data-action="{action}"]').click()
        expect(self.at('#dialog')).to_be_visible()
        expect(self.at('#content code')).to_have_text(line)
        expect(self.tx).to_have_count(before)
        self.at('#cancel' if cancel else '#ok').click()
        expect(self.at('#dialog')).to_be_hidden()
        if cancel:
            expect(self.tx).to_have_count(before)
            return
        self.ready()
        expect(self.tx).to_have_count(before + (2 if readback else 1))
        expect(self.tx.nth(before)).to_have_text(line)
        if readback:
            expect(self.tx.last).to_have_text('REP 1')
            expect(self.rx.last).to_have_text('REP END 0')

    # Feed WebView2-shaped events directly to the app. No COM device is opened.
    def event(self, kind, data='', **extra):
        self.page.evaluate('e => window.onLinkEvent(e)', dict(Kind=kind, Data=data, **extra))

    def request(self, op, action=None):
        self.page.wait_for_function('() => window.requests.length > 0')
        request = self.page.evaluate('() => window.requests.shift()')
        self.assertEqual(request['Op'], op)
        if action:
            self.assertEqual(request['Action'], action)
        return request

    def bridge_connect(self, saved=None):
        self.request('scan')
        self.request('loadOffsets')
        if saved is not None:
            self.event('savedOffsets', saved)
        self.event('ports', Ports=['COM3', 'COM12'])
        expect(self.at('#connect')).to_be_disabled()
        self.at('#port').select_option('COM12')
        expect(self.at('#connect')).to_be_enabled()
        self.at('#connect').click()
        self.assertEqual(self.request('open')['Port'], 'COM12')
        self.event('open', 'COM12')
        self.request('send', 'version')
        self.event('tx', 'VER')
        self.event('data', 'VE')
        self.event('data', 'R\r\nVER KingFisher Flex 1.2 711-20\r\nVER EN')
        expect(self.at('#read')).to_be_disabled()
        self.event('data', 'D 0\r\n')
        self.ready()

    def test_bridge_fragmented_report_and_async_temperature(self):
        self.bridge_connect()
        self.at('#read').click()
        self.request('send', 'check')
        self.event('tx', 'REP 1')
        self.event('data', 'REP\r')
        self.event('data', '\nTEM 24 22\r\nREP 1 50 50 12')
        self.event('data', '0 -130 -5\r\n')
        expect(self.at('#repeat')).to_be_disabled()
        self.assertEqual(self.page.evaluate('requests.length'), 0)
        self.event('data', 'REP END 0\r\n')
        self.ready()
        for tab, expected in [('head', 120), ('magnet', 50), ('round', 50),
                              ('heater', -130), ('shield', -5)]:
            self.tab(tab)
            self.assertEqual(self.offset(), expected)
        self.tab('temp')
        expect(self.at('#block')).to_have_text('24 °C')
        expect(self.at('#ambient')).to_have_text('22 °C')
        self.event('data', 'TEM <MIN >MAX\r\n')
        expect(self.at('#block')).to_have_text('<MIN °C')
        expect(self.at('#ambient')).to_have_text('>MAX °C')
        self.event('data', 'REP 2 <b>example</b>\r\n')
        expect(self.at('#log')).to_contain_text('<b>example</b>')
        expect(self.at('#log span b')).to_have_count(0)

    def test_bridge_ordinary_disconnect(self):
        self.bridge_connect()
        self.at('#connect').click()
        self.request('send', 'quit')
        self.event('tx', 'QIT')
        self.event('data', 'QIT\r\n')
        self.assertEqual(self.page.evaluate('requests.length'), 0)
        self.event('data', 'QIT END 0\r\n')
        self.request('close')
        self.event('closed')
        expect(self.at('#status')).to_contain_text('Disconnected')

    def test_bridge_missing_reply(self):
        self.bridge_connect()
        self.page.clock.install()
        self.at('#repeat').click()
        self.request('send', 'check')
        self.event('tx', 'REP 1')
        self.event('data', 'REP\r\nREP 1 5 2')
        self.page.clock.fast_forward(6500)
        expect(self.at('#notice')).to_contain_text('Timed out')
        self.event('data', ' 3 1 4\r\nREP END 0\r\n')
        self.assertEqual(self.page.evaluate('requests.length'), 0)
        expect(self.at('#read')).to_be_disabled()
        expect(self.at('[data-action]:enabled')).to_have_count(0)

    def test_bridge_inconsistent_readback(self):
        self.bridge_connect()
        self.at('#read').click()
        self.request('send', 'check')
        self.event('tx', 'REP 1')
        report = 'REP\r\nREP 1 50 50 120 -130 -5\r\nREP END 0\r\n'
        self.event('data', report)
        self.at('#amount').fill('2')
        self.at('[data-action="headUp"]').click()
        self.at('#ok').click()
        request = self.request('send', 'headUp')
        self.assertTrue(request['Confirm'])
        self.assertEqual(request['Value'], '2')
        self.event('tx', 'PAR 1 0 0 -2 0 0')
        self.event('data', 'PAR\r\nPAR END 0\r\n')
        self.request('send', 'check')
        self.event('tx', 'REP 1')
        self.event('data', report)
        expect(self.at('#notice')).to_contain_text('verification failed')
        expect(self.at('[data-action]:enabled')).to_have_count(0)
        self.assertEqual(self.page.evaluate('requests.length'), 0)

    def test_bridge_stop_on_error_then_unplug(self):
        self.bridge_connect()
        self.at('#repeat').click()
        self.request('send', 'check')
        self.event('tx', 'REP 1')
        self.event('data', 'REP\r\nREP END 8\r\n')
        expect(self.at('#read')).to_be_disabled()
        expect(self.at('#ack')).to_be_enabled()
        self.assertEqual(self.page.evaluate('requests.length'), 0)
        self.at('#ack').click()
        expect(self.at('#content code')).to_have_text('EAK')
        self.at('#ok').click()
        self.assertTrue(self.request('send', 'ack')['Confirm'])
        self.event('tx', 'EAK')
        self.event('data', 'EAK\r\nEAK END 0\r\n')
        self.ready()
        self.at('#read').click()
        self.request('send', 'check')
        self.event('tx', 'REP 1')
        self.event('data', 'REP\r\nREP 1 10')
        self.event('closed', 'USB disconnected')
        expect(self.at('#status')).to_contain_text('Disconnected')
        expect(self.at('#read')).to_be_disabled()
        expect(self.at('[data-action]:enabled')).to_have_count(0)
        expect(self.at('#log')).to_contain_text('USB disconnected')

    def test_bridge_abort_during_move(self):
        self.bridge_connect()
        expect(self.at('#abort')).to_be_enabled()
        self.tab('round')
        self.at('#plate').select_option('3')
        self.at('[data-action="roundMove"]').click()
        self.at('#ok').click()
        self.request('send', 'roundMove')
        # Abort is sent at once, with no dialog, before the move's write is acknowledged.
        self.at('#abort').click()
        expect(self.at('#dialog')).to_be_hidden()
        request = self.request('send', 'abort')
        self.assertTrue(request['Confirm'])
        expect(self.at('#abort')).to_be_disabled()
        self.event('tx', 'MOR 3')
        self.event('tx', '\x1b')
        self.event('data', 'MOR\r\nMOR END 0\r\n')
        expect(self.at('#read')).to_be_disabled()
        self.event('data', 'ABO END 0\r\n')
        self.ready()
        expect(self.at('#notice')).to_be_hidden()
        expect(self.tx.last).to_have_text('<ESC> Abort')
        expect(self.at('#log')).to_contain_text('Abort complete')
        self.assertEqual(self.page.evaluate('requests.length'), 0)

    def test_bridge_abort_clears_fault(self):
        self.bridge_connect()
        self.tab('magnet')
        self.at('[data-action="magnetAdjust"]').click()
        expect(self.at('#content code')).to_have_text('MOM 1')
        self.at('#ok').click()
        self.request('send', 'magnetAdjust')
        self.event('tx', 'MOM 1')
        self.event('data', 'MOM\r\nMOM END 12\r\n')
        expect(self.at('#read')).to_be_disabled()
        expect(self.at('#abort')).to_be_enabled()
        self.at('#abort').click()
        self.request('send', 'abort')
        self.event('tx', '\x1b')
        self.event('data', 'ABO END 0\r\n')
        self.ready()
        expect(self.at('#status')).to_contain_text('Connected')

    def test_simulated_abort(self):
        self.connect()
        expect(self.at('#abort')).to_be_enabled()
        self.at('#abort').click()
        expect(self.at('#abort')).to_be_disabled()
        self.ready()
        expect(self.tx.last).to_have_text('<ESC> Abort')
        expect(self.rx.last).to_have_text('ABO END 0')
        self.at('#connect').click()
        expect(self.at('#abort')).to_be_disabled()

    def backup(self, choice):
        self.at('#backup').click()
        self.at(f'#content [data-choice="{choice}"]').click()

    def test_save_restore_and_factory_offsets(self):
        self.connect()
        self.at('#backup').click()
        expect(self.at('#content')).to_contain_text('Read offsets first')
        self.at('#cancel').click()
        original = self.read()
        # The first read keeps an automatic copy, so Save asks to replace it.
        expect(self.at('#log')).to_contain_text('saved automatically as a starting point')
        self.backup('save')
        expect(self.at('#title')).to_have_text('Replace the saved offsets?')
        self.at('#ok').click()
        expect(self.at('#log')).to_contain_text('Saved offsets for DEMO')
        self.tab('magnet')
        self.at('#amount').select_option('+30')
        self.action('magnetMove', 'PAR 1 0 +30 0 0 0', readback=True)
        self.tab('head')
        self.backup('restore')
        expect(self.at('#content code')).to_have_text('PAR 1 0 -30 0 0 0')
        self.at('#ok').click()
        self.ready()
        expect(self.at('#log')).to_contain_text('Offset change verified by readback')
        self.assertEqual(self.offset(), original)
        self.at('#backup').click()
        expect(self.at('#content [data-choice="restore"]')).to_be_disabled()
        self.at('#cancel').click()
        self.backup('factory')
        expect(self.at('#content')).to_contain_text('clears the instrument')
        self.at('#ok').click()
        self.ready()
        for tab in ('head', 'magnet', 'heater', 'shield', 'round'):
            self.tab(tab)
            self.assertEqual(self.offset(), 0)
        self.backup('restore')
        self.at('#ok').click()
        self.ready()
        self.tab('head')
        self.assertEqual(self.offset(), original)

    def records(self, op):
        return self.page.evaluate('op => records.filter(r => r.Op === op)', op)

    def test_bridge_session_log_and_history(self):
        self.bridge_connect('{}')
        self.assertEqual([r['Text'] for r in self.records('logStart')], ['711-20'])
        self.event('logStarted', r'C:\Users\tech\Documents\K-Link\Logs\K-Link-711-20-x.txt')
        expect(self.at('#log')).to_contain_text('being saved automatically')
        self.at('#read').click()
        self.request('send', 'check')
        self.event('tx', 'REP 1')
        self.event('data', 'REP\r\nREP 1 1 2 3 4 5\r\nREP END 0\r\n')
        self.ready()
        # First read on this PC keeps an automatic copy.
        stored = self.request('storeOffsets')
        self.assertIn('"automatic": true', stored['Text'])
        self.event('offsetsStored')
        self.tab('heater')
        self.at('#amount').fill('500')
        self.at('[data-action="heaterDown"]').click()
        self.at('#ok').click()
        expect(self.at('#title')).to_have_text('Large offset change')
        self.at('#ok').click()
        self.request('send', 'heaterDown')
        self.event('tx', 'PAR 1 0 0 0 -500 0')
        self.event('data', 'PAR\r\nPAR END 0\r\n')
        self.request('send', 'check')
        self.event('tx', 'REP 1')
        self.event('data', 'REP\r\nREP 1 1 2 3 -496 5\r\nREP END 0\r\n')
        self.ready()
        history = [json.loads(r['Text'])['Fields'] for r in self.records('history')]
        self.assertEqual(history[0][1], 'Automatic backup on first connection')
        self.assertEqual(history[1][1:], ['Heater offset -500', 'PAR 1 0 0 0 -500 0',
                                          '1 2 3 4 5', '1 2 3 -496 5', 'Verified by readback'])
        self.at('#connect').click()
        self.request('send', 'quit')
        self.event('tx', 'QIT')
        self.event('data', 'QIT\r\nQIT END 0\r\n')
        self.request('close')
        self.event('closed')
        self.page.wait_for_function("records.some(r => r.Op === 'logEnd')")
        text = ''.join(r['Text'] for r in self.records('logAppend'))
        self.assertIn('PAR 1 0 0 0 -500 0', text)
        self.assertIn('Port closed.', text)

    def test_bridge_error_explanations(self):
        self.bridge_connect()
        self.tab('round')
        self.at('[data-action="roundMove"]').click()
        self.at('#ok').click()
        self.request('send', 'roundMove')
        self.event('tx', 'MOR 1')
        self.event('data', 'MOR\r\nMOR END 12\r\n')
        expect(self.at('#notice')).to_contain_text('turntable cannot turn while the heater is up')
        expect(self.at('#notice')).to_contain_text('Acknowledge error')
        expect(self.at('#status')).to_contain_text('Movement not allowed')

    def test_bridge_saved_offsets_storage(self):
        self.request('scan')
        self.assertEqual(self.request('loadOffsets')['Op'], 'loadOffsets')
        self.event('savedOffsets', '{"711-20":{"offsets":[1,2,3,4,5],"saved":"2026-12-16T00:00:00Z"}}')
        self.event('ports', Ports=['COM12'])
        self.at('#connect').click()
        self.request('open')
        self.event('open', 'COM12')
        self.request('send', 'version')
        self.event('tx', 'VER')
        self.event('data', 'VER\r\nVER KingFisher Flex 1.2 711-20\r\nVER END 0\r\n')
        self.ready()
        self.at('#read').click()
        self.request('send', 'check')
        self.event('tx', 'REP 1')
        self.event('data', 'REP\r\nREP 1 1 2 3 4 -15\r\nREP END 0\r\n')
        self.ready()
        self.backup('restore')
        self.at('#ok').click()
        request = self.request('send', 'restoreOffsets')
        self.assertEqual(request['Value'], '0 0 0 0 +20')
        self.assertTrue(request['Confirm'])
        self.event('tx', 'PAR 1 0 0 0 0 +20')
        self.event('data', 'PAR\r\nPAR END 0\r\n')
        self.request('send', 'check')
        self.event('tx', 'REP 1')
        self.event('data', 'REP\r\nREP 1 1 2 3 4 5\r\nREP END 0\r\n')
        self.ready()
        self.backup('save')
        expect(self.at('#title')).to_contain_text('Replace')
        self.at('#ok').click()
        stored = self.request('storeOffsets')
        self.assertIn('"711-20"', stored['Text'])
        self.event('offsetsStored')
        expect(self.at('#log')).to_contain_text('saved to this computer')

    def test_diagnostics_and_reconnect(self):
        self.connect()
        baseline = self.read()
        n = self.tx.count()
        self.at('#repeat').click()
        expect(self.tx).to_have_count(n + 5, timeout=8000)
        self.ready()
        self.assertEqual(self.tx.all_inner_texts()[n:], ['REP 1'] * 5)
        self.assertEqual(self.offset(), baseline)
        for section in (0, 2, 3, 4):
            self.at('#reports').click()
            self.at('#content button').filter(has_text=f'REP {section}').click()
            self.ready()
            expect(self.tx.last).to_have_text(f'REP {section}')
            expect(self.rx.last).to_have_text('REP END 0')
        self.at('#connect').click()
        expect(self.at('#status')).to_contain_text('Disconnected')
        expect(self.at('#read')).to_be_disabled()
        expect(self.at('[data-action]:enabled')).to_have_count(0)
        self.connect()
        self.assertEqual(self.read(), baseline)

    def test_head_and_heater_inputs(self):
        self.connect()
        up = self.at('[data-action="headUp"]')
        self.at('#amount').fill('2')
        expect(up).to_be_disabled()
        previous = self.read()
        for bad in ('', '0', '01', '-2', '+2', '1e1', '3.4', 'abc', '32768'):
            self.at('#amount').fill(bad)
            expect(up).to_be_disabled()
            expect(self.at('[data-action="headDown"]')).to_be_disabled()
        self.at('#amount').fill('2')
        self.action('headUp', 'PAR 1 0 0 -2 0 0', cancel=True)
        self.assertEqual(self.offset(), previous)
        self.action('headUp', 'PAR 1 0 0 -2 0 0', readback=True)
        self.assertEqual(self.offset(), previous - 2)
        self.action('headDown', 'PAR 1 0 0 +2 0 0', readback=True)
        self.assertEqual(self.offset(), previous)
        self.tab('heater')
        heater = self.offset()
        self.at('#amount').fill('3')
        self.action('heaterUp', 'PAR 1 0 0 0 +3 0', readback=True)
        self.assertEqual(self.offset(), heater + 3)
        self.action('heaterDown', 'PAR 1 0 0 0 -3 0', readback=True)
        self.assertEqual(self.offset(), heater)

    def test_other_axes_and_plate(self):
        self.connect()
        self.read()
        for tab, action, line in (
            ('magnet', 'magnetMove', 'PAR 1 0 -20 0 0 0'),
            ('shield', 'shieldMove', 'PAR 1 0 0 0 0 -20'),
            ('round', 'roundAdjust', 'PAR 1 -20 0 0 0 0'),
        ):
            self.tab(tab)
            previous = self.offset()
            self.at('#amount').select_option('-20')
            self.action(action, line, readback=True)
            self.assertEqual(self.offset(), previous - 20)
        self.at('#plate').select_option('8')
        self.action('roundMove', 'MOR 8', cancel=True)
        self.action('roundMove', 'MOR 8')

    def test_temperature_and_logs(self):
        self.connect()
        self.tab('temp')
        self.action('tempStart', 'TEM 50 2700')
        for field in ('block', 'ambient'):
            expect(self.at('#' + field)).to_have_text(re.compile(r'\d+.*°C'))
        self.action('tempCool', 'TEM 15 2500')
        self.action('tempEnd', 'TEM 0 0')
        self.at('#follow').click()
        expect(self.at('#follow')).to_have_attribute('aria-pressed', 'false')
        self.at('#filter').select_option('TX')
        expect(self.rx).to_have_count(0)
        expect(self.tx.last).to_have_text('TEM 0 0')
        self.at('#filter').select_option('RX')
        expect(self.tx).to_have_count(0)
        expect(self.rx.last).to_have_text('TEM END 0')
        with self.page.expect_download() as event:
            self.at('#export').click()
        data = event.value.path().read_text(encoding='utf-8')
        self.assertIn('SIM\tTX\tTEM 0 0', data)
        self.assertIn('SIM\tRX\tTEM END 0', data)
        self.at('#filter').select_option('')
        self.at('#clear').click()
        self.at('#cancel').click()
        expect(self.tx.last).to_have_text('TEM 0 0')
        self.at('#clear').click()
        self.at('#ok').click()
        expect(self.tx).to_have_count(0)
        expect(self.rx).to_have_count(0)

    def test_responsive_layout(self):
        self.connect()
        self.read()
        for width, height in [(1190, 810), (900, 640), (520, 480), (390, 844), (360, 720)]:
            self.page.set_viewport_size({'width': width, 'height': height})
            for tab in ('head', 'magnet', 'heater', 'shield', 'round', 'temp'):
                with self.subTest(viewport=width, tab=tab):
                    self.tab(tab)
                    self.assertLessEqual(self.page.evaluate('document.body.scrollWidth'), width)
                    self.assertEqual(self.page.evaluate('''() => Array.from(
                       document.querySelectorAll("button,nav,.card,.toolbar,.actions")
                    ).filter(node=>node.scrollWidth>node.clientWidth+1)
                     .map(node=>node.id||node.textContent)'''), [])
        self.at('#help').click()
        expect(self.at('#dialog')).to_be_visible()
        self.page.keyboard.press('Escape')
        expect(self.at('#dialog')).to_be_hidden()


if __name__ == '__main__':
    unittest.main(verbosity=2)
