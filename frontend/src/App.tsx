import { useMemo, useState, type FormEvent } from "react";

type Format = "markdown" | "json";
type Result = { format: Format; content: string; from: string; to: string; repositoryURL: string };
type APIError = { error?: string };
type Footer = { Token: string; Value: string };
type Commit = {
	Hash: string;
	Type: string;
	Scope: string;
	Description: string;
	Conventional: boolean;
	Breaking: boolean;
	BreakingDetails: string;
	RevertReferences: string[] | null;
	MigrationFooters: Footer[] | null;
};
type Section = { Name: string; Commits: Commit[] };
type Document = { Sections: Section[] };
type PreviewCommit = { kind: string; scope: string; description: string; hash: string; breaking: boolean; details: Footer[] };
type PreviewSection = { name: string; commits: PreviewCommit[] };

const API_URL = (import.meta.env.VITE_API_URL || "http://localhost:8080").replace(/\/$/, "");
const SAMPLE_REPOSITORY = "https://github.com/octocat/Hello-World";

function unescapeMarkdown(value: string) {
	return value.replace(/\\([\\`*_{}\[\]()#+\-.!>|~])/g, "$1");
}

function markdownSections(source: string): PreviewSection[] {
	const sections: PreviewSection[] = [];
	let current: PreviewSection | undefined;
	let commit: PreviewCommit | undefined;
	let currentDetail: Footer | undefined;
	for (const line of source.split("\n")) {
		if (line.startsWith("## ")) {
			current = { name: unescapeMarkdown(line.slice(3)), commits: [] };
			sections.push(current);
			commit = undefined;
			currentDetail = undefined;
			continue;
		}
		if (line.startsWith("- ") && current) {
			const typed = line.match(/^- \*\*(.+?):\*\* (.*?)(?: `([0-9a-fA-F]+)`)$/);
			const plain = line.match(/^- (.*?)(?: `([0-9a-fA-F]+)`)$/);
			const heading = typed?.[1] ?? "";
			const parsedHeading = heading.match(/^([^(!]+)(?:\((.*)\))?(!)?$/);
			commit = {
				kind: unescapeMarkdown(parsedHeading?.[1] ?? ""),
				scope: unescapeMarkdown(parsedHeading?.[2] ?? ""),
				description: unescapeMarkdown(typed?.[2] ?? plain?.[1] ?? line.slice(2)),
				hash: typed?.[3] ?? plain?.[2] ?? "",
				breaking: Boolean(parsedHeading?.[3]),
				details: [],
			};
			currentDetail = undefined;
			current.commits.push(commit);
			continue;
		}
		const detail = line.match(/^\s+- \*\*(.+?):\*\* (.*)$/);
		if (detail && commit) {
			currentDetail = { Token: unescapeMarkdown(detail[1]), Value: unescapeMarkdown(detail[2]) };
			commit.details.push(currentDetail);
		} else if (line.startsWith("    ") && currentDetail) {
			currentDetail.Value += `\n${unescapeMarkdown(line.trim())}`;
		}
	}
	return sections;
}

function jsonSections(source: string): PreviewSection[] {
	try {
		const document = JSON.parse(source) as Document;
		return (document.Sections ?? []).map((section) => ({
			name: section.Name,
			commits: (section.Commits ?? []).map((commit) => ({
				kind: commit.Type,
				scope: commit.Scope,
				description: commit.Description,
				hash: commit.Hash?.slice(0, 7) ?? "",
				breaking: commit.Breaking,
				details: [
					...(commit.BreakingDetails ? [{ Token: "BREAKING CHANGE", Value: commit.BreakingDetails }] : []),
					...(commit.RevertReferences ?? []).map((value) => ({ Token: "Reverts", Value: value })),
					...(commit.MigrationFooters ?? []),
				],
			})),
		}));
	} catch {
		return [];
	}
}

function Icon({ name }: { name: "list" | "file" | "link" | "download" | "copy" | "arrow" | "check" }) {
	const common = { width: 15, height: 15, viewBox: "0 0 16 16", fill: "none", stroke: "currentColor", strokeWidth: 1.5, strokeLinecap: "round" as const, strokeLinejoin: "round" as const, "aria-hidden": true as const };
	if (name === "list") return <svg {...common}><path d="M6 4h7M6 8h7M6 12h7"/><circle cx="3" cy="4" r=".7" fill="currentColor"/><circle cx="3" cy="8" r=".7" fill="currentColor"/><circle cx="3" cy="12" r=".7" fill="currentColor"/></svg>;
	if (name === "file") return <svg {...common}><path d="M4 1.8h5l3.2 3.3v9.1H4z"/><path d="M9 2v3.4h3M6 8h4M6 10.5h4"/></svg>;
	if (name === "link") return <svg {...common}><path d="M6.3 9.7 9.7 6.3M5.8 11.8H4.7a3 3 0 0 1 0-6h2M10.2 4.2h1.1a3 3 0 0 1 0 6h-2"/></svg>;
	if (name === "download") return <svg {...common}><path d="M8 2.3v7.4M5.2 7.2 8 10l2.8-2.8M3 12.3v1.2h10v-1.2"/></svg>;
	if (name === "copy") return <svg {...common}><rect x="5.1" y="4.9" width="8" height="9" rx="1.2"/><path d="M10.8 4.9V3.6a1 1 0 0 0-1-1H3.8a1 1 0 0 0-1 1v7.1a1 1 0 0 0 1 1h1.3"/></svg>;
	if (name === "check") return <svg {...common}><path d="m3.2 8.2 3.1 3.1 6.5-6.5"/></svg>;
	return <svg {...common}><path d="M2.5 8h10M8.4 3.9 12.5 8l-4.1 4.1"/></svg>;
}

export default function App() {
	const [repositoryURL, setRepositoryURL] = useState("");
	const [fromRevision, setFromRevision] = useState("");
	const [toRevision, setToRevision] = useState("HEAD");
	const [format, setFormat] = useState<Format>("markdown");
	const [result, setResult] = useState<Result | null>(null);
	const [loading, setLoading] = useState(false);
	const [error, setError] = useState("");
	const [notice, setNotice] = useState("");
	const [rawMode, setRawMode] = useState(false);

	const sections = useMemo(() => result ? result.format === "json" ? jsonSections(result.content) : markdownSections(result.content) : [], [result]);
	const commitCount = sections.reduce((count, section) => count + section.commits.length, 0);
	const state = loading ? "Loading" : error ? "Error" : result ? "Success" : "Empty";
	const filename = result?.format === "json" ? "changelog.json" : "CHANGELOG.md";

	async function generateChangelog(event: FormEvent<HTMLFormElement>) {
		event.preventDefault();
		setLoading(true);
		setError("");
		setNotice("");
		setResult(null);
		setRawMode(false);
		try {
			const response = await fetch(`${API_URL}/api/changelog`, {
				method: "POST",
				headers: { "Content-Type": "application/json" },
				body: JSON.stringify({ repository_url: repositoryURL, from: fromRevision, to: toRevision, format }),
			});
			const payload = (await response.json()) as Result | APIError;
			if (!response.ok) throw new Error("error" in payload ? payload.error || "Could not generate the changelog." : "Could not generate the changelog.");
			if (!("content" in payload) || !("format" in payload)) throw new Error("The API returned an unexpected response.");
			setResult({ ...payload, from: fromRevision.trim(), to: toRevision.trim() || "HEAD", repositoryURL });
		} catch (requestError) {
			setError(requestError instanceof Error ? requestError.message : "Could not connect to the API.");
		} finally {
			setLoading(false);
		}
	}

	function loadSample() {
		setRepositoryURL(SAMPLE_REPOSITORY);
		setFromRevision("HEAD~1");
		setToRevision("HEAD");
		setError("");
		setNotice("");
	}

	async function copyResult() {
		if (!result || loading) return;
		try {
			await navigator.clipboard.writeText(result.content);
			setNotice("Copied to clipboard");
			setError("");
		} catch {
			setError("Clipboard access is unavailable in this browser.");
		}
	}

	function downloadResult() {
		if (!result || loading) return;
		const extension = result.format === "json" ? "json" : "md";
		const blob = new Blob([result.content], { type: result.format === "json" ? "application/json" : "text/markdown" });
		const objectURL = URL.createObjectURL(blob);
		const link = document.createElement("a");
		link.href = objectURL;
		link.download = `CHANGELOG.${extension}`;
		document.body.appendChild(link);
		link.click();
		link.remove();
		URL.revokeObjectURL(objectURL);
		setNotice(`Downloaded CHANGELOG.${extension}`);
	}

	return <div className="site-shell">
		<header className="nav-bar">
			<a className="brand" href="#top"><span className="brand-icon"><Icon name="list" /></span><span>Changelog Writer</span></a>
			<nav aria-label="Main navigation"><a href="https://github.com/sarvieka/changelog-writer-from-git#readme" target="_blank" rel="noreferrer">Documentation</a><a href="https://github.com/sarvieka/changelog-writer-from-git" target="_blank" rel="noreferrer">GitHub <span aria-hidden="true">↗</span></a></nav>
		</header>

		<main id="top">
			<section className="hero">
				<p className="hero-eyebrow">Developer tooling <span>/</span> release engineering</p>
				<h1>Your Git history, clearly told.</h1>
				<p>Transform raw Git commits between any two revisions into structured, publication-ready release notes in Markdown or JSON.</p>
			</section>

			<section className="workbench" aria-label="Changelog workspace">
				<form className="configuration" onSubmit={generateChangelog}>
					<div className="config-heading"><h2>Configuration</h2><button className="sample-action" type="button" onClick={loadSample}><Icon name="list" /> Load sample</button></div>
					<label className="input-label">GitHub repository URL
						<div className="input-wrap"><Icon name="link" /><input type="url" required value={repositoryURL} onChange={(event) => setRepositoryURL(event.target.value)} placeholder="https://github.com/owner/repository" /></div>
						<small>Public GitHub repositories only</small>
					</label>
					<div className="revision-row">
						<label className="input-label">Starting revision<input type="text" required value={fromRevision} onChange={(event) => setFromRevision(event.target.value)} placeholder="v1.0.0" /></label>
						<label className="input-label">Ending revision<input type="text" value={toRevision} onChange={(event) => setToRevision(event.target.value)} placeholder="HEAD" /></label>
					</div>
					<fieldset className="format-picker"><legend>Output format</legend><div className="format-segments">
						{(["markdown", "json"] as const).map((option) => <button type="button" key={option} aria-pressed={format === option} className={format === option ? "selected" : ""} onClick={() => setFormat(option)}>{option === "markdown" ? "Markdown" : "JSON"}</button>)}
					</div></fieldset>
					<button className="generate-button" type="submit" disabled={loading}>{loading ? <><span className="spinner" />Generating changelog…</> : <>Generate changelog <Icon name="arrow" /></>}</button>
					{error && <p className="form-error" role="alert">{error}</p>}
					<div className="config-meta"><span>Conventional commits &amp; PR titles</span><span>REST v3</span></div>
				</form>

				<section className="output-panel" aria-label="Changelog output">
					<div className="output-toolbar">
					<div className="file-label"><Icon name="file" /><strong>{filename}</strong><span className="range-chip">{result ? `${result.from}..${result.to}` : `${fromRevision || "from"}..${toRevision || "HEAD"}`}</span></div>
						<div className="toolbar-actions">
							<div className="view-toggle" role="group" aria-label="Output view"><button type="button" aria-pressed={!rawMode} className={!rawMode ? "active" : ""} onClick={() => setRawMode(false)} disabled={!result}>Preview</button><button type="button" aria-pressed={rawMode} className={rawMode ? "active" : ""} onClick={() => setRawMode(true)} disabled={!result}>‹› Raw</button></div>
							<button className="toolbar-button" type="button" onClick={copyResult} disabled={!result || loading}><Icon name="copy" /> Copy</button>
							<button className="toolbar-button" type="button" onClick={downloadResult} disabled={!result || loading}><Icon name="download" /> Download</button>
						</div>
					</div>

					<div className="output-content" aria-live="polite">
						{loading ? <div className="feedback-banner loading"><span className="spinner dark" />Cloning repository and generating changelog…</div> : result ? <div className="feedback-banner success"><Icon name="check" />Generated {commitCount} {commitCount === 1 ? "commit" : "commits"} across {sections.length} sections for <code>{result.repositoryURL.replace(/^https:\/\/github\.com\//, "")}</code>.{notice && <span className="notice">{notice}</span>}</div> : error ? <div className="feedback-banner failure">{error}</div> : null}

						{result && rawMode ? <pre className="raw-output"><code>{result.content}</code></pre> : result ? <div className="rendered-output"><h2>Release {result.from} <span>→</span> {result.to}</h2><div className="release-meta">{commitCount} {commitCount === 1 ? "commit" : "commits"}</div>{sections.map((section) => <section className="release-section" key={section.name}><h3>{section.name}</h3>{section.commits.map((commit, index) => <article className="commit-row" key={`${commit.hash}-${index}`}><div className="commit-copy"><p>{commit.scope && <code className="scope">{commit.scope}:</code>}{commit.kind && !commit.scope && <code className="scope">{commit.kind}:</code>} {commit.description}{commit.kind && commit.scope && <span className="commit-type">{commit.kind}</span>}{commit.breaking && <span className="breaking-tag">breaking</span>}</p>{commit.details.map((detail, detailIndex) => <p className="commit-detail" key={`${detail.Token}-${detailIndex}`}><strong>{detail.Token}:</strong> {detail.Value}</p>)}</div>{commit.hash && <code className="hash-chip" title={commit.hash}>{commit.hash}</code>}</article>)}</section>)}</div> : <div className="empty-output"><Icon name="file" /><p>Your generated changelog will appear here.</p><span>Enter a public GitHub repository and revision range to get started.</span></div>}
					</div>
					<footer className="status-bar"><span>Generated · {result?.format === "json" ? "JSON" : "Markdown"}</span><span className="status-group">State: <b className={`state state-${state.toLowerCase()}`}>{state}</b></span></footer>
				</section>
			</section>
		</main>
		<footer className="page-footer"><span>Changelog Writer</span><span>Built for clean releases.</span></footer>
	</div>;
}
