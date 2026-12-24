package localmodel

// Downloadable local auxiliary models per class (Lucas
// 2026-12-24, M-437): the same classes OpenRouter offers can run
// on the person's own machine when the hardware allows, so Chase
// does not depend on an API or spend balance. Nothing is
// preloaded: each model downloads only after the person confirms,
// from Hugging Face, resumable, with verified license, exact size
// and SHA-256 (Download enforces all three). Engines are external
// optional binaries (llama.cpp, whisper.cpp, Piper, ONNX) invoked
// by Chase, never CGO inside the Go binary, so portability and
// the light weight stay intact. Where no honest local engine
// exists for humble hardware (image/video generation), the class
// stays API-optional and Chase says so.

import "fmt"

// LocalAux is one downloadable local model for an auxiliary class.
type LocalAux struct {
	Class     string // embeddings | rerank | transcription | speech | decision | text
	Engine    string // external engine that serves it
	MinRAMGB  float64
	NoteES    string
	Model     Model
	Available bool // false = declared not ready, never faked
}

var LocalAuxCatalog = []LocalAux{
	{
		Class: "embeddings", Engine: "llama.cpp (llama-server --embedding)",
		MinRAMGB: 1, Available: true,
		NoteES: "memoria por significado en tu equipo, sin API; índice versionado por modelo y dimensión",
		Model: Model{
			ID: "nomic-embed-text-v1.5-q4km", Name: "Nomic Embed Text v1.5 Q4_K_M",
			File:      "nomic-embed-text-v1.5.Q4_K_M.gguf",
			URL:       "https://huggingface.co/nomic-ai/nomic-embed-text-v1.5-GGUF/resolve/main/nomic-embed-text-v1.5.Q4_K_M.gguf",
			SizeBytes: 84106624, SHA256: "d4e388894e09cf3816e8b0896d81d265b55e7a9fff9ab03fe8bf4ef5e11295ac",
			License: "Apache-2.0", Verified: "2026-12-24",
		},
	},
	{
		Class: "transcription", Engine: "whisper.cpp",
		MinRAMGB: 1, Available: true,
		NoteES: "entender notas de voz en tu equipo, sin subir el audio; ideal para audios sensibles o mala conexión",
		Model: Model{
			ID: "whisper-small-q5_1", Name: "Whisper small q5_1 (whisper.cpp)",
			File:      "ggml-small-q5_1.bin",
			URL:       "https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-small-q5_1.bin",
			SizeBytes: 190085487, SHA256: "ae85e4a935d7a567bd102fe55afc16bb595bdb618e11b2fc7591bc08120411bb",
			License: "MIT", Verified: "2026-12-24",
		},
	},
	{
		Class: "rerank", Engine: "ONNX Runtime (binario externo)",
		MinRAMGB: 1, Available: true,
		NoteES: "orden fino de búsqueda en tu equipo; BM25 local va primero y el orden es relativo, sin umbral fijo",
		Model: Model{
			ID: "ms-marco-minilm-l6-v2-quint8", Name: "MS MARCO MiniLM L6 v2 (ONNX quint8)",
			File:      "model_quint8_avx2.onnx",
			URL:       "https://huggingface.co/cross-encoder/ms-marco-MiniLM-L-6-v2/resolve/main/onnx/model_quint8_avx2.onnx",
			SizeBytes: 23200716, SHA256: "c80a8b34256ea453093d612e3ac48d3d965a0c0a48c7906709af8b8e28461bf9",
			License: "Apache-2.0", Verified: "2026-12-24",
		},
	},
	{
		Class: "speech", Engine: "Piper (binario externo)",
		MinRAMGB: 1, Available: true,
		NoteES: "voz en español en tu equipo; verifica la licencia de la voz antes de redistribuirla",
		Model: Model{
			ID: "piper-es-davefx-medium", Name: "Piper es_ES davefx medium",
			File:      "es_ES-davefx-medium.onnx",
			URL:       "https://huggingface.co/rhasspy/piper-voices/resolve/main/es/es_ES/davefx/medium/es_ES-davefx-medium.onnx",
			SizeBytes: 63221984, SHA256: "d2c9224e122321aac3c33343957fff4d0f465226cb74c66b0f520ca3f8c0dd07",
			License: "MIT", Verified: "2026-12-24",
		},
	},
	{
		Class: "decision", Engine: "llama.cpp (motor propio de Chase)",
		MinRAMGB: 2, Available: true,
		NoteES: "clasificar y responder sí o no con el modelo local de Chase, solo como herramienta y nunca antes que el modelo principal",
		Model:  Catalog[0],
	},
	{
		Class: "image", Engine: "", MinRAMGB: 0, Available: false,
		NoteES: "generar imagen en un PC humilde no es honesto prometerlo; API opcional con confirmación de costo",
	},
	{
		Class: "video_generation", Engine: "", MinRAMGB: 0, Available: false,
		NoteES: "generar video local exige GPU dedicada; apagado por defecto, API opcional asíncrona",
	},
}

// LocalTextCandidates are downloadable local text models under
// evaluation, NOT recommendations. pengsonal/DeepSeek-V4-All-
// Devices-GGUF (checked 2026-12-24: 9 likes, 101 downloads) does
// not host an official DeepSeek V4: its 4B/9B files are Qwen3.5
// distills labelled UNCENSORED-heretic. The card declares
// license other/mixed-mit-apache-2.0 while its sources section
// attributes the hosted files to an Apache-2.0 chain (Qwen base,
// xtools-at heretic, mradermacher GGUF, each card apache-2.0
// when checked). Until that chain is verified end to end and
// Spanish quality is tested on real hardware, every entry stays
// Available=false: catalogued with exact size, SHA-256 and RAM
// floor (file + ~2 GB) for a future confirmed, resumable
// download, never preloaded and never auto-picked. Matching
// mmproj vision files exist (4B 366895008 bytes, 9B 624230112
// bytes) and are not catalogued until the same gate passes.
var LocalTextCandidates = []LocalAux{
	{Class: "text", Engine: "llama.cpp (motor propio de Chase)", MinRAMGB: 5, Available: false,
		NoteES: "candidato en evaluación, no recomendado: destilado Qwen3.5 4B uncensored-heretic, no es DeepSeek V4 oficial; licencia other/mixed por verificar en la cadena y español sin probar",
		Model: Model{ID: "qwen35-4b-heretic-q3_k_m", Name: "Destilado Qwen3.5 4B uncensored-heretic Q3_K_M (candidato, no DeepSeek V4 oficial)", File: "DeepSeek-V4-Pro-Qwen3.5-4B-UNCENSORED-heretic.Q3_K_M.gguf", URL: "https://huggingface.co/pengsonal/DeepSeek-V4-All-Devices-GGUF/resolve/main/DeepSeek-V4-Pro-Qwen3.5-4B-UNCENSORED-heretic.Q3_K_M.gguf", SizeBytes: 2318809152, SHA256: "cdf56f772febcbbde7b282c75b697500a87841ed9f3f0086f970995f5be4225d", License: "other/mixed-mit-apache-2.0 (por verificar)", Verified: "2026-12-24"}},
	{Class: "text", Engine: "llama.cpp (motor propio de Chase)", MinRAMGB: 5, Available: false,
		NoteES: "candidato en evaluación, no recomendado: destilado Qwen3.5 4B uncensored-heretic, no es DeepSeek V4 oficial; licencia other/mixed por verificar en la cadena y español sin probar",
		Model: Model{ID: "qwen35-4b-heretic-q4_k_m", Name: "Destilado Qwen3.5 4B uncensored-heretic Q4_K_M (candidato, no DeepSeek V4 oficial)", File: "DeepSeek-V4-Pro-Qwen3.5-4B-UNCENSORED-heretic.Q4_K_M.gguf", URL: "https://huggingface.co/pengsonal/DeepSeek-V4-All-Devices-GGUF/resolve/main/DeepSeek-V4-Pro-Qwen3.5-4B-UNCENSORED-heretic.Q4_K_M.gguf", SizeBytes: 2783449152, SHA256: "1f4fc7260a536f3fbbb9bf23fe85f6fe7e544b7a858bedb6fc7f7000e7622b81", License: "other/mixed-mit-apache-2.0 (por verificar)", Verified: "2026-12-24"}},
	{Class: "text", Engine: "llama.cpp (motor propio de Chase)", MinRAMGB: 6, Available: false,
		NoteES: "candidato en evaluación, no recomendado: destilado Qwen3.5 4B uncensored-heretic, no es DeepSeek V4 oficial; licencia other/mixed por verificar en la cadena y español sin probar",
		Model: Model{ID: "qwen35-4b-heretic-q6_k", Name: "Destilado Qwen3.5 4B uncensored-heretic Q6_K (candidato, no DeepSeek V4 oficial)", File: "DeepSeek-V4-Pro-Qwen3.5-4B-UNCENSORED-heretic.Q6_K.gguf", URL: "https://huggingface.co/pengsonal/DeepSeek-V4-All-Devices-GGUF/resolve/main/DeepSeek-V4-Pro-Qwen3.5-4B-UNCENSORED-heretic.Q6_K.gguf", SizeBytes: 3563030592, SHA256: "9a8c0eb8fb8fe19a3d5805b7a477ed04cbeae2cf151139f7360e533521b693d4", License: "other/mixed-mit-apache-2.0 (por verificar)", Verified: "2026-12-24"}},
	{Class: "text", Engine: "llama.cpp (motor propio de Chase)", MinRAMGB: 7, Available: false,
		NoteES: "candidato en evaluación, no recomendado: destilado Qwen3.5 4B uncensored-heretic, no es DeepSeek V4 oficial; licencia other/mixed por verificar en la cadena y español sin probar",
		Model: Model{ID: "qwen35-4b-heretic-q8_0", Name: "Destilado Qwen3.5 4B uncensored-heretic Q8_0 (candidato, no DeepSeek V4 oficial)", File: "DeepSeek-V4-Pro-Qwen3.5-4B-UNCENSORED-heretic.Q8_0.gguf", URL: "https://huggingface.co/pengsonal/DeepSeek-V4-All-Devices-GGUF/resolve/main/DeepSeek-V4-Pro-Qwen3.5-4B-UNCENSORED-heretic.Q8_0.gguf", SizeBytes: 4610582592, SHA256: "0ddb4fa7bb5fc1766e767b3592d6eae0a912f734b19048089b9ef3d95039d3c8", License: "other/mixed-mit-apache-2.0 (por verificar)", Verified: "2026-12-24"}},
	{Class: "text", Engine: "llama.cpp (motor propio de Chase)", MinRAMGB: 7, Available: false,
		NoteES: "candidato en evaluación, no recomendado: destilado Qwen3.5 9B uncensored-heretic, no es DeepSeek V4 oficial; licencia other/mixed por verificar en la cadena y español sin probar",
		Model: Model{ID: "qwen35-9b-heretic-q3_k_m", Name: "Destilado Qwen3.5 9B uncensored-heretic Q3_K_M (candidato, no DeepSeek V4 oficial)", File: "DeepSeek-V4-Pro-Qwen3.5-9B-UNCENSORED-heretic.Q3_K_M.gguf", URL: "https://huggingface.co/pengsonal/DeepSeek-V4-All-Devices-GGUF/resolve/main/DeepSeek-V4-Pro-Qwen3.5-9B-UNCENSORED-heretic.Q3_K_M.gguf", SizeBytes: 4737611616, SHA256: "fc4da244a865eeb4203c86c9b0240e7e181d7723d400d5f2bb6f84ffbdf7d889", License: "other/mixed-mit-apache-2.0 (por verificar)", Verified: "2026-12-24"}},
	{Class: "text", Engine: "llama.cpp (motor propio de Chase)", MinRAMGB: 8, Available: false,
		NoteES: "candidato en evaluación, no recomendado: destilado Qwen3.5 9B uncensored-heretic, no es DeepSeek V4 oficial; licencia other/mixed por verificar en la cadena y español sin probar",
		Model: Model{ID: "qwen35-9b-heretic-q4_k_m", Name: "Destilado Qwen3.5 9B uncensored-heretic Q4_K_M (candidato, no DeepSeek V4 oficial)", File: "DeepSeek-V4-Pro-Qwen3.5-9B-UNCENSORED-heretic.Q4_K_M.gguf", URL: "https://huggingface.co/pengsonal/DeepSeek-V4-All-Devices-GGUF/resolve/main/DeepSeek-V4-Pro-Qwen3.5-9B-UNCENSORED-heretic.Q4_K_M.gguf", SizeBytes: 5780092768, SHA256: "b4363b5710a29a03cab49bc10df92ca688f891eba1a63cae912e4d96f3fd7a65", License: "other/mixed-mit-apache-2.0 (por verificar)", Verified: "2026-12-24"}},
	{Class: "text", Engine: "llama.cpp (motor propio de Chase)", MinRAMGB: 10, Available: false,
		NoteES: "candidato en evaluación, no recomendado: destilado Qwen3.5 9B uncensored-heretic, no es DeepSeek V4 oficial; licencia other/mixed por verificar en la cadena y español sin probar",
		Model: Model{ID: "qwen35-9b-heretic-q6_k", Name: "Destilado Qwen3.5 9B uncensored-heretic Q6_K (candidato, no DeepSeek V4 oficial)", File: "DeepSeek-V4-Pro-Qwen3.5-9B-UNCENSORED-heretic.Q6_K.gguf", URL: "https://huggingface.co/pengsonal/DeepSeek-V4-All-Devices-GGUF/resolve/main/DeepSeek-V4-Pro-Qwen3.5-9B-UNCENSORED-heretic.Q6_K.gguf", SizeBytes: 7558903648, SHA256: "a0abb45272377b819c80dcf666e32f5249e7afda1f22cd1bed930baa35a785da", License: "other/mixed-mit-apache-2.0 (por verificar)", Verified: "2026-12-24"}},
	{Class: "text", Engine: "llama.cpp (motor propio de Chase)", MinRAMGB: 12, Available: false,
		NoteES: "candidato en evaluación, no recomendado: destilado Qwen3.5 9B uncensored-heretic, no es DeepSeek V4 oficial; licencia other/mixed por verificar en la cadena y español sin probar",
		Model: Model{ID: "qwen35-9b-heretic-q8_0", Name: "Destilado Qwen3.5 9B uncensored-heretic Q8_0 (candidato, no DeepSeek V4 oficial)", File: "DeepSeek-V4-Pro-Qwen3.5-9B-UNCENSORED-heretic.Q8_0.gguf", URL: "https://huggingface.co/pengsonal/DeepSeek-V4-All-Devices-GGUF/resolve/main/DeepSeek-V4-Pro-Qwen3.5-9B-UNCENSORED-heretic.Q8_0.gguf", SizeBytes: 9786062688, SHA256: "75109e50a24e435e0670b5d8154f5507207d1566bff85ba58c6f02dcc2fdb840", License: "other/mixed-mit-apache-2.0 (por verificar)", Verified: "2026-12-24"}},
}

// LocalAuxFor returns the downloadable local option for a class
// and whether this machine can carry it.
func LocalAuxFor(class string, h Hardware) (LocalAux, bool, string) {
	for _, la := range LocalAuxCatalog {
		if la.Class != class {
			continue
		}
		if !la.Available {
			return la, false, la.NoteES
		}
		if h.RAMGB > 0 && h.RAMGB+0.3 < la.MinRAMGB {
			return la, false, fmt.Sprintf("este equipo tiene %.1f GB de RAM y %s pide %.0f GB; mejor API opcional o herramientas locales", h.RAMGB, la.Model.Name, la.MinRAMGB)
		}
		return la, true, la.NoteES
	}
	return LocalAux{}, false, "sin modelo local catalogado para esa clase"
}

// DownloadLocalAux downloads one class model after confirmation.
// The caller owns the confirmation; this never runs by itself.
func DownloadLocalAux(class, dir string, progress func(done, total int64)) (string, error) {
	la, ok, why := LocalAuxFor(class, Detect())
	if !ok {
		return "", fmt.Errorf("%s", why)
	}
	if err := validateCatalogModel(la.Model); err != nil {
		return "", err
	}
	return Download(la.Model, dir, progress)
}
