#!/usr/bin/env python3
"""Writes out/assets/licenses.txt: python3 licenses.py. The long texts are the ones Pallas for Windows has."""
import os, re
here = os.path.dirname(os.path.abspath(__file__)); r = lambda p: open(here + '/../' + p, encoding='utf-8').read().strip()
t = ['Pallas\n\n' + r('LICENSE'),
     'The speech file\n\nKroko-ASR community model for English (streaming Zipformer), by Banafo, https://huggingface.co/Banafo/Kroko-ASR, unchanged, in the form made for sherpa-onnx. Creative Commons Attribution-ShareAlike 4.0: https://creativecommons.org/licenses/by-sa/4.0/',
     'sherpa-onnx 1.13.8, by the Next-gen Kaldi team, https://github.com/k2-fsa/sherpa-onnx, and the Kotlin library, by JetBrains. Apache License 2.0: https://www.apache.org/licenses/LICENSE-2.0\n\nIt contains eSpeak NG (GPL version 3 or later), which Pallas for Android doesn\'t use. Because of it, the app as a whole may be passed on under the GNU General Public License, version 3 (below). All of the source: https://github.com/AuroraDizon/Pallas and the addresses above.',
     'ONNX Runtime, https://github.com/microsoft/onnxruntime. MIT License. Copyright (c) Microsoft Corporation.\n\n' + re.sub(r'^.*?(?=Permission is hereby)', '', r('LICENSE'), flags=re.S),
     'Letters\n\n' + '\n\n'.join(r('web/fonts/OFL-%s.txt' % n) for n in ('Literata', 'Inter', 'Marcellus')), r('GPL-3.txt')]
os.makedirs(here + '/out/assets', exist_ok=True); open(here + '/out/assets/licenses.txt', 'w', encoding='utf-8').write(('\n\n' + '-' * 40 + '\n\n').join(t))
