# htr

Handwritten Text Recognition

## Requirements

### System Dependencies

- **ImageMagick** (required for `htr create` command)
  - Used for image processing, word detection, and image manipulation
  - Install via:
    - macOS: `brew install imagemagick`
    - Ubuntu/Debian: `apt-get install imagemagick`
    - Windows: [Download from ImageMagick website](https://imagemagick.org/script/download.php)

## Install

You can install `htr` using homebrew

```
brew tap lehigh-university-libraries/homebrew https://github.com/lehigh-university-libraries/homebrew
brew install lehigh-university-libraries/homebrew/htr
```

### Download Binary

Instead of homebrew, you can download a binary for your system from [the latest release](https://github.com/lehigh-university-libraries/htr/releases/latest)

Then put the binary in a directory that is in your `$PATH`


## Usage

The HTR tool supports multiple providers for text extraction from images. Set the appropriate environment variables for your chosen provider or create them in a `.env` file.

Embedding HTR in another Go service does not require environment variables or
filesystem paths. Use the explicit byte-oriented clients documented in
[Provider client library](docs/PROVIDER_CLIENTS.md).

For Ollama, both `providers.Request` (the byte-oriented client) and
`providers.Config` (the historical `ExtractText` adapter) accept these optional
per-request fields:

```go
request.NumCtx = 16384
request.Format = json.RawMessage(`{"type":"object","properties":{"text":{"type":"string"}},"required":["text"]}`)
request.Think = new(bool) // Explicitly disable thinking.
```

`NumCtx: 0`, an empty `Format`, and `Think: nil` omit their respective options
and preserve Ollama's defaults. Negative context sizes are rejected.
`Format` accepts a JSON schema object or the encoded JSON string `"json"` for JSON mode;
when set, the response text is returned unchanged so prose cleanup cannot
damage JSON. `Think` distinguishes omitted, false, and true. These fields
are ignored by other providers and do not add CLI flags. See the
[Ollama generate API](https://docs.ollama.com/api/generate) for the wire format.

### Supported Providers

#### OpenAI (default)
- Provider: `openai`
- Environment variable: `OPENAI_API_KEY`
- Default: `gpt-6.1-sol`. Also evaluate `gpt-6-astra` and `gpt-6-luna`.
- `--reasoning-effort low|medium|high|xhigh|max` controls reasoning on current
  models; the default is `low`. GPT-6.1 Sol and Astra reject `none`.
- HTR omits temperature for reasoning requests. Older explicitly selected models
  retain their sampling behavior; arbitrary API model IDs remain supported.

#### Anthropic Claude
- Provider: `claude`
- Environment variable: `ANTHROPIC_API_KEY`
- Default: `claude-sonnet-5-5`. Also evaluate `claude-opus-5-5`,
  `claude-haiku-5-5`, and `claude-fable-5-1` where your account has access.
- Current Claude models omit temperature, join all response text blocks, and
  default to a 16,000-token output budget covering thinking and text. Use
  `--reasoning-effort` to select effort explicitly; otherwise the model's default
  applies. Older Claude models retain the 4,096-token default.

#### Azure OCR
- Provider: `azure`
- Environment variables: `AZURE_OCR_ENDPOINT`, `AZURE_OCR_API_KEY`
- Default: `prebuilt-read` on Document Intelligence v4.0 (GA API `2024-11-30`).
  Set the endpoint/key to a compatible Document Intelligence resource; a
  Computer Vision-only resource may not serve this route.
- Use `--model read-v3.2` with the old endpoint/key to reproduce legacy Computer
  Vision Read evaluations. Older Azure configs labeled `gpt-4o` retain that route.
- `AZURE_MODEL` can pin a different Document Intelligence model such as
  `prebuilt-layout`. Azure OCR is billed by pages, not LLM tokens.

#### Google Gemini
- Provider: `gemini`
- Environment variable: `GEMINI_API_KEY`
- Models: `gemini-4-argon` (default), `gemini-4-argon-cyber-permissive`, `gemini-3.8-flash`
- `--gemini-thinking-level low|medium|high` and `--gemini-max-output-tokens N` control
  reasoning spend on `ocr`, `eval`, and `layout`. Gemini 4 ignores temperature, so
  HTR omits it, and it rejects `minimal` thinking, so HTR refuses that locally.

#### Ollama
- Provider: `ollama`
- Environment variable: `OLLAMA_URL` (optional, defaults to `http://localhost:11434`)
- Environment variable: `OLLAMA_AUDIENCE` (optional, required only when invoking a private Cloud Run Ollama service that needs an explicit audience)
- Default: `gemma4:e4b`. Larger comparisons include `gemma4:12b`, `gemma4:31b`,
  and `qwen3.5:9b`; use a model already installed on your chosen Ollama server.
  HTR does not pull models or start a local inference server.

When `OLLAMA_URL` points at a private `*.run.app` Cloud Run service, HTR
automatically requests a Google identity token from the metadata server and
attaches it to the Ollama request. Set `OLLAMA_AUDIENCE` only if the service
uses a custom audience instead of its default Cloud Run URL.

### OCR

Extract text from a single image using one provider/model, without creating an eval file or comparing against ground truth.

```bash
# Print OCR text to stdout
htr ocr \
  --image path/to/image.jpg \
  --provider openai \
  --model gpt-6.1-sol

# Save OCR text to a file
htr ocr \
  --image path/to/image.jpg \
  --provider gemini \
  --model gemini-3.8-flash \
  --output page.txt

# Override the prompt when needed
htr ocr \
  --image https://example.org/page.jpg \
  --provider ollama \
  --model gemma4:e4b \
  --prompt "Extract all handwritten and printed text. Return only the text."
```

### Eval

Evaluate OCR/HTR performance by sending images to AI vision models and comparing their output against ground truth transcripts.

#### OpenAI Example
```bash
htr eval \
  --provider openai \
  --model gpt-6.1-sol \
  --prompt "Extract all text from this image" \
  --temperature 0.0 \
  --csv fixtures/images.csv \
  --dir /Volumes/2025-Lyrasis-Catalyst-Fund/ground-truth-documents
```

#### Azure OCR Example
```bash
htr eval \
  --provider azure \
  --prompt "Extract all text from this image" \
  --csv fixtures/images.csv \
  --dir /Volumes/2025-Lyrasis-Catalyst-Fund/ground-truth-documents
```

#### Gemini Example
```bash
htr eval \
  --provider gemini \
  --model gemini-3.8-flash \
  --prompt "Extract all text from this image" \
  --temperature 0.0 \
  --csv fixtures/images.csv \
  --dir /Volumes/2025-Lyrasis-Catalyst-Fund/ground-truth-documents
```

#### Ollama Example
```bash
htr eval \
  --provider ollama \
  --model gemma4:e4b \
  --prompt "Extract all text from this image" \
  --temperature 0.0 \
  --csv fixtures/images.csv \
  --dir /Volumes/2025-Lyrasis-Catalyst-Fund/ground-truth-documents
```

#### Handling Unknown Characters with `--ignore`

Sometimes ground truth transcripts contain characters that cannot be deciphered. Use the `--ignore` flag to mark these unknown characters and exclude them from accuracy calculations.

**How it works:**
- Mark unknown characters in ground truth with a special pattern (e.g., `|`)
- The LLM will still transcribe the unknown character in the image as something
- HTR will automatically skip the corresponding output in the transcription when calculating metrics
- If the ignore pattern is a **standalone word** (surrounded by spaces), skip the next word in the transcription
- If the ignore pattern is **within a word**, skip the next character in the transcription

**Examples:**

```bash
# Use pipe (|) to mark unknown characters
htr eval \
  --provider openai \
  --model gpt-6.1-sol \
  --prompt "Extract all text from this image" \
  --csv fixtures/images.csv \
  --ignore '|' \
  --dir ./ground-truth

# Use multiple ignore patterns (pipe and comma)
htr eval \
  --provider gemini \
  --model gemini-4-argon \
  --prompt "Extract all text from this image" \
  --csv fixtures/images.csv \
  --ignore '|' \
  --ignore ',' \
  --dir ./ground-truth
```

**Ground truth examples:**

```
# Unknown word (standalone)
Ground truth: "The quick | fox"
LLM output:   "The quick brown fox"
Result:       Compares "The quick fox" vs "The quick fox" (skips "brown")

# Unknown character (within word)
Ground truth: "d|te"
LLM output:   "date"
Result:       Compares "dte" vs "dte" (skips "a")

# Multiple unknowns
Ground truth: "The | cat , jumped"
LLM output:   "The quick cat suddenly jumped"
Result:       Compares "The cat jumped" vs "The cat jumped" (skips "quick" and "suddenly")
```

**Benefits:**
- More accurate evaluation metrics when dealing with damaged or unclear documents
- Ignored characters are counted separately in results
- Character and word accuracy rates exclude unknown characters from denominators

#### Single Line Mode

**`--single-line`**: Convert multi-line documents to single-line text

Removes all newlines, carriage returns, and tabs from ground truth and transcripts, normalizing multiple spaces to single spaces. This is useful when:
- Your ground truth uses line breaks but the model output doesn't (or vice versa)
- You want to focus on content accuracy regardless of line formatting
- You need to normalize whitespace for fair comparison

```bash
# Evaluate as single-line text
htr eval \
  --provider openai \
  --model gpt-6.1-sol \
  --prompt "Extract all text from this image" \
  --csv fixtures/images.csv \
  --single-line \
  --dir ./ground-truth
```

**Examples:**

```
# With --single-line
Ground truth: "Line 1\nLine 2"
Model output: "Line 1 Line 2"
Result:       Perfect match (newlines converted to spaces)

# With tabs and multiple spaces
Ground truth: "Hello\t\tWorld\n\nTest"
Model output: "Hello World Test"
Result:       Perfect match (tabs, newlines, and multiple spaces normalized)

### Create

Create hOCR XML files from images using custom word detection and LLM transcription:

```bash
# Create hOCR XML from an image (prints to stdout)
htr create --image path/to/image.jpg --provider ollama --model gemma4:e4b

# Save output to a file
htr create --image path/to/image.jpg --provider openai --model gpt-6.1-sol -o output.hocr

# Use different providers
htr create --image scan.png --provider gemini --model gemini-4-argon -o scan.hocr
```

**Note:** The `create` command requires ImageMagick to be installed on your system.

### Layout

Fill a blank PageXML or hOCR layout (for example, line or word boxes from a
Kraken or Loghi segmentation) with text. The model gets the page image and the
template and returns the template with each box transcribed. HTR matches the
boxes by element ID and writes the text into your original template, so
coordinates and IDs are never taken from the model. For PageXML, line and region
text is derived from word text.

```bash
# Transcribe into the boxes
htr layout --provider gemini --model gemini-4-argon \
  --image page.jpg --template page.xml -o filled.xml

# Align a known transcript into the boxes, keep the raw response, and score it
htr layout --provider gemini --model gemini-4-argon --gemini-thinking-level low \
  --image page.jpg --template page.hocr --transcript page.txt \
  --response-output response.xml --ground-truth page.gt.txt -o filled.hocr
```

A report is printed to stderr: boxes filled, boxes missing from the response,
boxes whose coordinates the model altered (the template's are kept), and token
usage. Go programs can call the same flow with `layout.Fill`; see
[Provider client library](docs/PROVIDER_CLIENTS.md#layout-templates).

### Eval External

Evaluate transcriptions from external OCR/HTR models (like Loghi, Tesseract, Kraken, etc.) against ground truth transcripts. This command reads pre-generated transcriptions from text files and compares them to ground truth without making any API calls.

#### Usage

```bash
# Evaluate external model transcriptions
htr eval-external \
  --csv loghi_results.csv \
  --name loghi \
  --dir ./transcriptions
```

#### CSV Format

The CSV file should have 2 columns:

```csv
transcript,transcription
ground-truth-1.txt,loghi-output-1.txt
ground-truth-2.txt,loghi-output-2.txt
```

Where:
- `transcript`: Path to the ground truth transcript file
- `transcription`: Path to the external model's transcription output file

#### Example Workflow

1. Run your images through an external HTR model (e.g., Loghi):
   ```bash
   # Example: Process images with Loghi
   for img in images/*.jpg; do
     loghi-htr predict --image "$img" --output "transcriptions/$(basename $img .jpg).txt"
   done
   ```

2. Create a CSV mapping ground truth to external transcriptions:
   ```csv
   transcript,transcription
   groundtruth/page1.txt,transcriptions/page1.txt
   groundtruth/page2.txt,transcriptions/page2.txt
   ```

3. Evaluate the external model's performance:
   ```bash
   htr eval-external --csv external_model.csv --name loghi --dir ./
   ```

4. View results alongside other model evaluations:
   ```bash
   htr summary loghi
   htr csv  # Compare all models including external ones
   ```

#### Testing Specific Rows

```bash
# Test just the first few rows
htr eval-external --csv external_model.csv --name loghi --rows 0,1,2 --dir ./
```

#### Using Flags with External Models

All evaluation flags work with external model evaluations:

**Using `--ignore` for unknown characters:**

```bash
# Evaluate with unknown character handling
htr eval-external \
  --csv external_model.csv \
  --name loghi \
  --ignore '|' \
  --dir ./

# Multiple ignore patterns
htr eval-external \
  --csv tesseract_results.csv \
  --name tesseract \
  --ignore '|' \
  --ignore ',' \
  --dir ./transcriptions
```

**Using `--single-line` for normalization:**

```bash
# Convert to single-line for comparison
htr eval-external \
  --csv external_model.csv \
  --name loghi \
  --single-line \
  --dir ./

# Combine with ignore patterns
htr eval-external \
  --csv tesseract_results.csv \
  --name tesseract \
  --single-line \
  --ignore '|' \
  --dir ./transcriptions
```

These flags are useful when:
- Your ground truth contains markers for unknown/unclear characters (`--ignore`)
- External model output has different line break formatting (`--single-line`)

### Summary

View summary statistics from existing evaluation results:

```bash
# List all available evaluation files
htr summary

# View summary for a specific evaluation
htr summary eval_2025-07-24_07-44-38.yaml

# Or just use the filename without extension
htr summary eval_2025-07-24_07-44-38
```

### CSV Export

Export aggregated evaluation results from all models as CSV/TSV format, sorted by performance:

```bash
# Export all evaluation results as TSV
htr csv

# Export with per-page cost calculation
htr csv --input-price 2.50 --output-price 10.0
```

#### Basic Usage

The `csv` command scans all YAML files in the `evals/` directory and aggregates performance metrics for each model:

```bash
htr csv
```

**Output columns:**
- Model name and configuration
- Total evaluations performed
- Average character similarity (0-1)
- Average character accuracy (0-1)
- Average word similarity (0-1)
- Average word accuracy (0-1)
- Average word error rate (0-1)

Results are sorted by word similarity (best to worst) and output in tab-separated format for easy import into spreadsheet software.

#### Cost Analysis

When you provide pricing information, the `csv` command includes per-page cost estimates:

```bash
htr csv --input-price 2.50 --output-price 10.0
```

**Additional columns with pricing:**
- Average input tokens per page
- Average output tokens per page
- **PageCost**: Estimated cost per page in dollars

**Example output:**
```
Model                          PageCost    AvgWordAccuracy
gpt-4o                        0.011250    0.605094
claude-sonnet-4-5-20250929    0.009845    0.598710
gemini-2.5-flash              0.003420    0.572504
```

#### Example Workflow

```bash
# 1. Run evaluations with different providers
htr eval --provider openai --model gpt-4o --prompt "Extract text" --csv images.csv
htr eval --provider claude --model claude-sonnet-4-5 --prompt "Extract text" --csv images.csv
htr eval --provider gemini --model gemini-2.5-flash --prompt "Extract text" --csv images.csv

# 2. Compare all models (performance only)
htr csv

# 3. Compare models with cost analysis
htr csv --input-price 2.50 --output-price 10.0

# 4. Save results to a file
htr csv --input-price 2.50 --output-price 10.0 > model_comparison.tsv
```

#### Pricing Notes

- Prices are specified as cost per million tokens
- Example: `--input-price 2.50` means $2.50 per 1M input tokens
- PageCost is calculated as: `(avgInputTokens / 1,000,000) × inputPrice + (avgOutputTokens / 1,000,000) × outputPrice`
- Only evaluations with token data will show cost information (OpenAI, Claude, Gemini, Ollama)
- Azure OCR evaluations will show `0.00` for tokens and cost (no token tracking)

### Cost Estimation

Estimate costs for large-scale document transcription based on token usage data from evaluation runs. The `cost` command analyzes token consumption from an evaluation file and projects costs for transcribing a larger number of documents.

#### How It Works

1. **Token Tracking**: When you run an evaluation, HTR automatically captures input and output token counts from API responses (OpenAI, Claude, Gemini, Ollama)
2. **Average Calculation**: The cost command calculates average tokens per document from your evaluation
3. **Cost Projection**: Estimates total cost for transcribing N documents based on your specified pricing

#### Usage

```bash
# Calculate cost estimate for an evaluation
htr cost gpt-4o --input-price 1.25 --output-price 10.0 --doc-count 1000
```

**Required flags:**
- `--input-price`: Cost per million input tokens (e.g., `1.25` for $1.25/1M tokens)
- `--output-price`: Cost per million output tokens (e.g., `10.0` for $10.00/1M tokens)

**Optional flags:**
- `--doc-count`: Number of documents to estimate (default: `1000`)

#### Example Workflow

```bash
# 1. Run an evaluation to collect token usage data
htr eval \
  --provider openai \
  --model gpt-4o \
  --prompt "Extract all text from this image" \
  --csv sample_docs.csv \
  --dir ./images

# 2. Calculate cost for 5000 documents using GPT-4o pricing
# Input: $2.50/1M tokens, Output: $10.00/1M tokens
htr cost gpt-4o --input-price 2.50 --output-price 10.0 --doc-count 5000
```

#### Example Output

```
=== COST ESTIMATION ===
File: gpt-4o.yaml
Provider: openai
Model: gpt-4o

=== Token Usage Statistics ===
Documents analyzed: 50
Average input tokens per document: 1847.32
Average output tokens per document: 456.18
Average total tokens per document: 2303.50

=== Pricing Configuration ===
Input token price: $2.50 per 1M tokens
Output token price: $10.00 per 1M tokens

=== Per Document Cost ===
Input cost: $0.004618
Output cost: $0.004562
Total cost: $0.009180

=== Estimated Cost for 5000 Documents ===
Input cost: $23.09
Output cost: $22.81
Total cost: $45.90
```

#### Token Support by Provider

- **OpenAI**: ✅ Full token tracking (input/output)
- **Claude**: ✅ Full token tracking (input/output)
- **Gemini**: ✅ Full token tracking (input/output)
- **Ollama**: ✅ Full token tracking (input/output)
- **Azure OCR**: ❌ No token data (service doesn't provide usage info)

#### Notes

- Token counts are captured directly from API responses, not calculated by HTR
- Evaluation YAML files store token data as `inputtokens` and `outputtokens` fields
- Cost estimates are based on averages across all documents in the evaluation
- Use a representative sample of documents for more accurate cost projections

## Testing Individual Items

You can test individual rows from your CSV to quickly evaluate a single provider:

```bash
# Test just the first row (index 0)
htr eval --provider azure --prompt "Extract all text from this image" --csv fixtures/images.csv --rows 0 --dir /path/to/images

# Test multiple specific rows
htr eval --provider gemini --model gemini-4-argon --prompt "Extract all text from this image" --csv fixtures/images.csv --rows 0,5,10 --dir /path/to/images
```


## Updating

### Homebrew

If homebrew was used, you can simply upgrade the homebrew formulae for htr

```
brew update && brew upgrade htr
```

### Download Binary

If the binary was downloaded and added to the `$PATH` updating htr could look as follows. Requires [gh](https://cli.github.com/manual/installation) and `tar`

```
# update for your architecture
ARCH="htr_Linux_x86_64.tar.gz"
TAG=$(gh release list --exclude-pre-releases --exclude-drafts --limit 1 --repo lehigh-university-libraries/htr | awk '{print $3}')
gh release download $TAG --repo lehigh-university-libraries/htr --pattern $ARCH
tar -zxvf $ARCH
mv htr /directory/in/path/binary/was/placed
rm $ARCH
```

#### Use Scribe Cloud Run segmentation with `htr layout`

Generate a blank PageXML template from a page image, then fill every detected
line with one full-page vision request:

```bash
# Local Google identity with run.routes.invoke permission on the segmentor.
# Keep the token out of command arguments and shell history.
umask 077
gcloud auth print-identity-token > /tmp/htr-segmentor-token
htr layout --image page.jpg \
  --segmentor-url https://YOUR-SEGMENTOR.run.app \
  --segmentor-token-file /tmp/htr-segmentor-token \
  --segmentor-model kraken --template-output blank.xml \
  --model gemini-4-argon --gemini-thinking-level low \
  --response-output response.xml -o filled.xml
rm /tmp/htr-segmentor-token
```

On Google Cloud, omit `--segmentor-token-file` to use the attached service
account's metadata identity token, with the service URL origin as its audience.
The Gemini API key still comes from the existing `.env`/provider configuration;
it is never sent to the segmentor. Segmentation requests have a 240-second limit.
`--timeout` bounds the whole segmentation and transcription operation (15 minutes
by default). This path accepts JPEG, PNG and GIF images.

Choose `--segmentor-model newspapers` for Scribe's PP-DocLayoutV3 reading order
plus Kraken line segmentation, if that route is deployed. Other server-registered
segmentation model IDs also work. The endpoint is the service base URL; HTR appends
`/v1/segment`.

Use exactly one of `--template` and `--segmentor-url`. Generated templates contain
one page-sized region and line rectangles in the service's reading order. The
current endpoint does not expose original baselines, polygons, region hierarchy,
or word boxes; HTR does not invent those. Out-of-page and empty results fail
before a vision call. `pkg/layout.Segment` exposes the same conversion to Go
callers using `remoteocr.Client`, including custom authentication.

For repeat cost/accuracy comparisons, reuse `--template blank.xml` and optionally
add `--transcript page.txt`. The saved blank template survives a failed vision
request. A full-template response can consume substantial output tokens; measure
input, output, thinking tokens, truncation failures and accuracy against the
crop-based approach before deciding whether this saves money.

### Current-model evals (verified 2026-10-14)

`eval`, `ocr`, `create` and `layout` resolve an omitted model from the selected
provider. `OPENAI_MODEL`, `CLAUDE_MODEL`, `GEMINI_MODEL`, `OLLAMA_MODEL` and
`AZURE_MODEL` override those defaults; an explicit `--model` wins. Existing eval
files with pinned models keep those models when rerun with `--config`.

```bash
htr eval --provider openai --model gpt-6.1-sol --reasoning-effort low \
  --max-output-tokens 16000 --timeout 15m \
  --prompt "Transcribe all text, preserving spelling and line breaks." \
  --csv fixtures/images.csv --dir /path/to/images

htr eval --provider claude --model claude-sonnet-5-5 --reasoning-effort low \
  --max-output-tokens 16000 --timeout 15m \
  --prompt "Transcribe all text, preserving spelling and line breaks." \
  --csv fixtures/images.csv --dir /path/to/images
```

Use the same CSV, rows and prompt for comparisons. `--max-output-tokens` applies
to OpenAI, Claude and Gemini; `--gemini-max-output-tokens` remains an alias.
Gemini still uses `--gemini-thinking-level`, while Ollama uses its server/model
configuration. Eval output tokens include billed thinking tokens; `thoughttokens` in saved YAML
is an informational breakdown where the provider reports it separately.
Capped OpenAI/Claude responses return an output-limit error with usage preserved.
The current eval runner logs and skips failed rows, so its cost summary covers
successful rows only; inspect failures before comparing accuracy or total spend.
Each run writes `evals/MODEL.yaml`; copy that file before rerunning the same model
with a different effort or output budget. No historical eval results are migrated.

Sources for the defaults and wire compatibility:
[OpenAI models](https://developers.openai.com/api/docs/models),
[GPT-6 migration](https://developers.openai.com/api/docs/guides/latest-model),
[Claude models](https://platform.claude.com/docs/en/models/overview),
[Claude migration](https://platform.claude.com/docs/en/models/sonnet-5-5/migration-guide),
[Gemini models](https://ai.google.dev/gemini-api/docs/models),
[Ollama Gemma 4](https://ollama.com/library/gemma4),
[Azure Document Intelligence](https://learn.microsoft.com/en-us/azure/ai-services/document-intelligence/whats-new).

## Evaluate page classification

`classify-eval` sends labeled local page images to Gemini and compares the
returned material, layout, and language labels with a CSV. It defaults to
`gemini-3.5-flash-lite` and uses `GEMINI_API_KEY` from the environment:

```sh
htr classify-eval --csv pages.csv > predictions.csv
```

The CSV header is `image,material,layout,language`. Image paths are relative
to the CSV; only local files are accepted. Each image is sent to Google, so
select material appropriate for that service. Labels are:

- `material`: `printed`, `typewritten`, `manuscript`, `mixed`, `none`, `unknown`.
  `manuscript` means handwriting of any age.
- `layout`: `simple`, `multi_column`, `complex`, `table`, `image_only`, `unknown`
- `language`: a lowercase ISO 639-3 code, such as `eng` or `lat`, or `mixed` or `unknown`.
  The command checks the code's format, not whether it is an assigned ISO code.

The output lists reference and predicted labels and token usage per page; a
summary on stderr includes matches for each field. Output and thinking tokens
are separate and both are billed. Requests run sequentially and stop on an
error; partial results already written remain available. The five-page
`fixtures/classification/scribe-local.csv` sample includes five images copied
from Scribe and has provisional AI-assigned labels, not human ground truth.
Gemini error messages are printed to stderr for CLI requests. The API key is
redacted, but provider messages may contain other request details.

## Layout conversion and segmentation evaluation

Use `htr convert`, `htr segment`, `htr segeval`, and `htr segeval-external` to
convert and compare OCR layouts. The [segmentation guide](docs/SEGEVAL.md) covers
formats, document profiles, provider configuration, crop recognition, and
saved-result backfill. [ROADMAP.md](docs/ROADMAP.md) records provider selection
criteria, benchmark evidence, and future work.

Transcription evaluation also supports `mistral-ocr` (`MISTRAL_API_KEY`),
`openai-compatible` (`--endpoint`, `--api-key-env`) and `azure-layout`.
Use `--normalize markdown` with markdown output. For open-model handwriting
comparisons, the roadmap recommends evaluating Qwen3-VL 8B via `ollama`.

### OCR model comparisons

Run `htr eval --help` for transcription presets and `htr segment --help` or
`htr segeval --help` for segmentation presets. The llama.cpp model configuration
and checksums are in `config/llama-models.ini` and `config/ocr-model-weights.json`.
