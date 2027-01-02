import {
	BlockTypeSelect,
	BoldItalicUnderlineToggles,
	CreateLink,
	codeBlockPlugin,
	codeMirrorPlugin,
	headingsPlugin,
	InsertCodeBlock,
	InsertTable,
	ListsToggle,
	linkDialogPlugin,
	linkPlugin,
	listsPlugin,
	MDXEditor,
	quotePlugin,
	tablePlugin,
	thematicBreakPlugin,
	toolbarPlugin,
	UndoRedo,
} from "@mdxeditor/editor";
import "@mdxeditor/editor/style.css";
import { useState } from "react";
import remarkGfm from "remark-gfm";
import remarkParse from "remark-parse";
import { unified } from "unified";
import { Button } from "#/components/ui/button";

const supported = new Set([
	"root",
	"paragraph",
	"text",
	"heading",
	"emphasis",
	"strong",
	"inlineCode",
	"break",
	"thematicBreak",
	"blockquote",
	"list",
	"listItem",
	"link",
	"code",
	"table",
	"tableRow",
	"tableCell",
]);
function canUseRichText(markdown: string): boolean {
	try {
		const tree = unified().use(remarkParse).use(remarkGfm).parse(markdown);
		const visit = (node: {
			type: string;
			children?: unknown[];
			checked?: boolean | null;
		}): boolean =>
			supported.has(node.type) &&
			node.checked == null &&
			(node.children ?? []).every((child) => visit(child as typeof node));
		return visit(tree);
	} catch {
		return false;
	}
}

export function MarkdownEditor({
	value,
	onChange,
}: {
	value: string;
	onChange: (value: string) => void;
}) {
	const [source, setSource] = useState(() => !canUseRichText(value));
	const [error, setError] = useState<string | undefined>(() =>
		canUseRichText(value)
			? undefined
			: "This Markdown contains content that rich text cannot safely edit.",
	);
	return (
		<div className="min-w-0 space-y-2">
			<Button
				type="button"
				variant="outline"
				onClick={() => {
					if (source && !canUseRichText(value)) {
						setError(
							"This Markdown contains content that rich text cannot safely edit.",
						);
						return;
					}
					setSource(!source);
					setError(undefined);
				}}
			>
				{source ? "Rich text" : "Markdown source"}
			</Button>
			{error && (
				<p role="alert" className="text-destructive">
					{error} Your source is preserved; edit it in Markdown mode.
				</p>
			)}
			{source ? (
				<textarea
					aria-label="Markdown source"
					className="min-h-64 w-full rounded-md border bg-background p-3 font-mono"
					value={value}
					onChange={(event) => onChange(event.target.value)}
				/>
			) : (
				<MDXEditor
					markdown={value}
					onChange={(markdown, initial) => {
						if (!initial) onChange(markdown);
					}}
					onError={({ error: message }) => {
						setError(message);
						setSource(true);
					}}
					contentEditableClassName="min-h-64 p-3 [&_h1]:text-2xl [&_h1]:font-bold [&_h2]:text-xl [&_h2]:font-bold [&_h3]:text-lg [&_h3]:font-semibold [&_ul]:list-disc [&_ol]:list-decimal [&_ul]:pl-6 [&_ol]:pl-6"
					plugins={[
						headingsPlugin(),
						listsPlugin(),
						linkPlugin(),
						linkDialogPlugin(),
						quotePlugin(),
						thematicBreakPlugin(),
						tablePlugin(),
						codeBlockPlugin({ defaultCodeBlockLanguage: "" }),
						codeMirrorPlugin(),
						toolbarPlugin({
							toolbarContents: () => (
								<>
									<UndoRedo />
									<BoldItalicUnderlineToggles />
									<BlockTypeSelect />
									<ListsToggle />
									<CreateLink />
									<InsertCodeBlock />
									<InsertTable />
								</>
							),
						}),
					]}
				/>
			)}
		</div>
	);
}
