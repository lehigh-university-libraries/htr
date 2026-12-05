# OCR model evaluations

HTR can evaluate OCR models through the existing bounded
OpenAI-compatible transport. `htr eval --preset NAME` resolves a model ID,
prompt, output budget, endpoint and normalization into the saved evaluation.
Explicit flags override these defaults. Presets and saved `--config` reruns
are mutually exclusive. The selected credential environment variable must be
supplied again on a rerun; credentials are never persisted.

These are evaluation candidates, not quality endorsements. They do not change
HTR's default model, download weights, start services, or automatically route pages.

## Transcription

| Preset | Default served model | Runtime |
|---|---|---|
| `chandra2-q4`, `chandra2-q8` | same as preset | llama.cpp, port 8090 |
| `glm-ocr` | `glm-ocr` | llama.cpp, port 8090 |
| `lightonocr3-1b-q8` | same as preset | llama.cpp, port 8090 |
| `lightonocr3-4b-q4`, `lightonocr3-4b-q8` | same as preset | llama.cpp, port 8090 |
| `ovisocr3` | `ovisocr3-f16` | llama.cpp, port 8090 |
| `qwen35-4b` | `qwen35-4b-q8` | llama.cpp, port 8090 |
| `dots-mocr` | `dots-mocr-q8` | llama.cpp, port 8090 |
| `lightonocr3-0.8b`, `lightonocr3-1b` | `lightonai/LightOnOCR-3-{0.8B,1B}` | compatible server, ports 8086/8087 |
| `paddleocr-vl` | `OpenGryd/PaddleOCR-VL-1.6-MLX-16bit` | compatible server, port 8081 |
| `nemotron-parse` | `geoHeil/Nemotron-3.5-Parse-MLX-bf16` | compatible server, port 8083 |
| `genizah-v21b`, `genizah-v22a` | `isaacmg/qwen3-vl-8b-hebrew-{v21b,v22a}-ckpt` | compatible server, port 8085 |
| `rapidocr`, `tesseract` | `rapidocr:en`, `tesseract:eng` | compatible classic OCR server, port 8771 |
| `kotenocr` | `ndlkotenocr-lite` | compatible KotenOCR server, port 8770 |
| `mineru` | `mineru-vlm` | compatible MinerU server, port 8772 |

The classic/KotenOCR/MinerU routes need their corresponding model-specific
services: they are not generic llama.cpp models. Override `--endpoint` and
`--model` when your server uses another address or alias. For example, MLX
servers may use a local weight directory as their model name. Genizah v21b's
reference checkpoint is revision `6724c32cd0f6296223978ae69635fc782d2dbb03`;
v22a is `f1ad6300b7941641aeb84b4f249e197cc0c56d7e`.

[GGUF weight metadata](../config/ocr-model-weights.json) records filenames,
repositories and SHA-256 values. Download only the models you
want and their shared vision projectors into `models/`, verifying each SHA-256.
These are multi-gigabyte files. The repository names and checksums describe
specific artifacts; review the upstream model terms for your use.
[llama.cpp presets](../config/llama-models.ini) use those filenames:

```sh
llama-server --models-preset config/llama-models.ini --port 8090
# Configure your server to require this key, or use a non-secret placeholder
# only when testing a loopback server that ignores authentication.
export OPENAI_COMPATIBLE_API_KEY=local-eval
htr eval --preset chandra2-q4 --csv fixtures/images.csv --dir /path/to/images
htr eval --preset lightonocr3-4b-q8 --csv fixtures/images.csv --dir /path/to/images
htr eval --preset ovisocr3 --endpoint https://your-server/v1/chat/completions \
  --model your-served-alias --csv fixtures/images.csv --dir /path/to/images
```

LightOn presets send an image with **no text part**. An explicit `--prompt`
switches back to image-plus-prompt mode. This explicit image-only setting is
saved and restored by `--config`. Other models still require a nonempty prompt.
Qwen thinking is disabled in the llama.cpp configuration; otherwise a server
may return reasoning instead of transcription. Server-side sampling (including
repetition penalties and Chandra DRY settings) is not set by these presets.

HTML/Markdown readers default to `--normalize markdown`. This removes markup
from the hypothesis for scoring, not from the stored raw response. It is not a
model-specific renderer: figure descriptions may remain, and HTML table cells
are flattened. Nemotron coordinate/class tags are removed as HTML-like tags,
but picture text is not filtered by class. Our Chandra, Ovis and Genizah prompts
are intentionally short transcription defaults. For comparable numbers, use a
checked, consistent text policy and inspect raw responses. Structured dots.mocr
JSON is not selected; its
preset uses plain transcription mode.

Use separate result copies when comparing configurations of the same model:
`eval` names its output by model and a later run can overwrite it. Inspect failed
rows before drawing conclusions; transcription summaries cover successful rows.

## Segmentation

HTR supports PP-DocLayoutV3 and Kraken BLLA, including the 2026 general
BLLA checkpoint and a KTIV Genizah fine-tune. The `segment` and `segeval`
presets select these experiment inputs:

| Preset | Provider | Model path | Evaluation level |
|---|---|---|---|
| `ppdoclayout-v3` | `ppdoclayout` | `PP-DocLayoutV3` | region |
| `kraken-blla-2026` | `kraken` | `models/blla-general-2026.mlmodel` | profile default, normally line |
| `kraken-genizah` | `kraken` | `models/genizah-ktivseg-e10.safetensors` | profile default, normally line |
| `layout+kraken-2026` | `layout+kraken` | `models/blla-general-2026.mlmodel` | profile default, normally line |

Run from the repository root or override `--model` with an absolute path.
Keep the source page in color for the Genizah model. Install a Kraken release
that supports these checkpoints. PP-DocLayoutV3 requires PaddleOCR and
`PADDLE_LAYOUT_MODEL_DIR` as documented in [segmentation evaluation](SEGEVAL.md).
ONNX and Paddle implementations of PP-DocLayoutV3 are different runtimes for
the same model; this change does not add an ONNX runtime.

Pinned segmentation downloads:

```sh
mkdir -p models
curl --fail --location \
  https://zenodo.org/records/22879549/files/blla.mlmodel \
  --output models/blla-general-2026.mlmodel
curl --fail --location \
  https://huggingface.co/isaacmg/kraken-genizah-segmenter/resolve/0f58d3f88bd0c5a17a493ebd1dde2ba3712952ae/ktivseg_e10.safetensors \
  --output models/genizah-ktivseg-e10.safetensors
sha256sum --check <<'CHECKSUMS'
a3ccc7309fe8df62d1cbd372706edc73db6a2a32806e3758522ed8528a734073  models/blla-general-2026.mlmodel
c4d29e841c2f1dbf9f712031c6b8cb839d4bfe363fb473e82c0dca4e40546488  models/genizah-ktivseg-e10.safetensors
CHECKSUMS

htr segeval --preset kraken-blla-2026 --csv pages.csv --output evals/blla-2026.yaml
htr segeval --preset kraken-genizah --csv pages.csv --output evals/genizah.yaml
htr segeval --preset layout+kraken-2026 --csv pages.csv --output evals/layout-kraken.yaml
htr segeval --preset ppdoclayout-v3 --csv pages.csv --output evals/layout-v3.yaml
htr segment --preset kraken-genizah page.png --to pagexml > page.xml
```

Ground truth must include the requested level: region evaluation cannot be
compared directly with line evaluation. Use the same pages, profile and level
for a fair comparison. `--level` explicitly overrides the preset. The resolved
provider, model path and level are persisted in the evaluation, so replaying a
saved config does not depend on the current preset table.

