import { useState } from "react";
import { Link } from "react-router-dom";
import { Button } from "../ui/Button";
import { UndoDialog } from "./UndoDialog";
import type { Intent } from "./historyApi";

interface Props {
  edition: string;
  revision: number;
  busy: boolean;
  refresh: () => void;
}
export function BatchEdit({ edition, revision, busy, refresh }: Props) {
  const [chapter, setChapter] = useState("");
  const [rating, setRating] = useState("");
  const [intent, select] = useState<Intent>();
  const [proposal, setProposal] = useState(0);
  const [path, setPath] = useState("");
  return (
    <details className="edit-batch">
      <summary>Глава и оценка вместе</summary>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          if (intent || busy) return;
          const base = { edition_id: edition, base_revision: revision };
          select({
            edits: [
              {
                ...base,
                operation: "progress_recorded",
                unit: "chapter",
                position: chapter.trim(),
              },
              { ...base, operation: "rating_set", rating: Number(rating) },
            ],
          });
        }}
      >
        <label className="library-field">
          Номер главы
          <input
            required
            maxLength={64}
            inputMode="decimal"
            value={chapter}
            onChange={(e) => setChapter(e.target.value)}
          />
        </label>
        <label className="library-field">
          Оценка от 1 до 10
          <input
            type="number"
            required
            min={1}
            max={10}
            value={rating}
            onChange={(e) => setRating(e.target.value)}
          />
        </label>
        <Button type="submit" disabled={busy || !!intent}>
          Проверить изменения
        </Button>
      </form>
      {proposal > 0 && (
        <p role="status">
          Предложение №{proposal} отправлено на проверку.{" "}
          <Link to="/history?proposals">Проверить статус</Link>
        </p>
      )}
      {path && (
        <p role="status">
          Сохранено. <Link to={path}>Открыть изменения</Link>
        </p>
      )}
      {intent && (
        <UndoDialog
          intent={intent}
          onClose={() => select(undefined)}
          onProposed={(seq) => {
            setProposal(seq);
            setPath("");
            select(undefined);
          }}
          onSaved={(result) => {
            setProposal(0);
            select(undefined);
            setPath(result.history_path);
            setChapter("");
            setRating("");
            refresh();
          }}
        />
      )}
    </details>
  );
}
