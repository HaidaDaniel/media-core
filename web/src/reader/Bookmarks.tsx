import { useLayoutEffect, useRef, useState } from "react";
import { Link } from "react-router-dom";
import { ApiError, get, newRequestID, post } from "../api/client";
import { Button } from "../ui";
import { bookmarkURL, positionLink, type BookmarkList, type Pin } from "./anchor";
import type { ReaderLocation } from "./renderer";

type Command = {request_id:string; expected_revision:number} &
  ({remove_id:string} | {name:string; anchor:Pin & ReaderLocation});

export function Bookmarks({ edition, pin, location }: {
  edition: string; pin?: Pin; location: () => ReaderLocation;
}) {
  const dialog = useRef<HTMLDialogElement>(null);
  const busy = useRef(false);
  const [open, setOpen] = useState(false);
  useLayoutEffect(() => {
    if (!open) return;
    const style = document.documentElement.style;
    const previous = style.overflow;
    style.overflow = "hidden";
    return () => { style.overflow = previous; };
  }, [open]);
  const [point, setPoint] = useState<ReaderLocation>();
  const [name, setName] = useState("");
  const [list, setList] = useState<BookmarkList>();
  const [retry, setRetry] = useState<Command>();
  const [saving, setSaving] = useState(false);
  const [message, setMessage] = useState("");
  const [remove, setRemove] = useState<string>();
  const endpoint = bookmarkURL(edition);

  async function refresh(success = "") {
    if (busy.current) return;
    busy.current = true;
    setSaving(true);
    setRemove(undefined);
    setList(undefined);
    setRetry(undefined);
    setMessage("Загружаем закладки…");
    try {
      setList(await get<BookmarkList>(endpoint));
      setMessage(success);
    } catch {
      setMessage(success + " Не удалось загрузить список закладок.");
    } finally {
      setSaving(false);
      busy.current = false;
    }
  }

  async function save(cmd: Command) {
    if (busy.current) return;
    busy.current = true;
    setSaving(true);
    setMessage("Сохраняем…");
    try {
      await post(endpoint, cmd);
    } catch (error) {
      if (error instanceof ApiError && error.status >= 400 && error.status < 500) {
        setRetry(undefined);
        setList(undefined);
        setMessage("Запрос отклонён. Обновите список и проверьте версию текста.");
      } else {
        setRetry(cmd);
        setMessage("Сохранение не подтверждено.");
      }
      setSaving(false);
      busy.current = false;
      return;
    }
    busy.current = false;
    setName("");
    await refresh("remove_id" in cmd ? "Закладка удалена" : "Закладка сохранена");
  }

  return <>
    <Button size="sm" onClick={() => {
      setPoint(location());
      dialog.current?.showModal();
      setOpen(true);
      if (!retry) void refresh();
    }}>Закладки</Button>
    <dialog ref={dialog} onClose={() => setOpen(false)} aria-label="Закладки" style={{overscrollBehavior:"contain",background:"var(--bg)", color:"inherit", width:"min(30rem,94vw)",
      maxHeight:"85vh", overflowWrap:"anywhere", borderRadius:"0.75rem", border:"1px solid currentColor"}}>
      <Button size="sm" onClick={() => dialog.current?.close()}>Закрыть</Button>
      <h2>Закладки</h2>
      <div aria-live="polite">{message}</div>
      {retry && <Button disabled={saving} onClick={() => save(retry)}>Повторить запрос</Button>}
      {(!list || retry) && <Button disabled={saving} onClick={() => refresh()}>Обновить список</Button>}
      {list && <>
        {pin && point && <form onSubmit={event => {
          event.preventDefault();
          if (!name.trim() || saving || retry || list.items.length >= 64) return;
          void save({request_id:newRequestID(),expected_revision:list.revision,name:name.trim(),anchor:{...pin,...point}});
        }}>
          <p>Глава {pin.chapter} · абзац {point.paragraph + 1}</p>
          <label>Название закладки
            <input maxLength={100} value={name} onChange={e => setName(e.target.value)} style={{maxWidth:"100%"}} />
          </label>
          <Button type="submit" disabled={saving || !!retry || !name.trim() || list.items.length >= 64}>Добавить закладку</Button>
          {list.items.length >= 64 && <p>Хранятся 64 закладки. Для новой удалите одну из них.</p>}
        </form>}
        {!list.items.length && <p>Закладок пока нет</p>}
        <ul>{list.items.map(b => <li key={b.id}>
          <Link to={positionLink(edition,b.anchor) + "#bookmark=" + b.id} onClick={() => dialog.current?.close()}>
            {b.name} · глава {b.anchor.chapter}, абзац {b.anchor.paragraph + 1}
            {b.anchor.selection && <> · {b.anchor.language} #{b.anchor.selection}</>}
            {b.stale && <> · Открыть прежнюю редакцию</>}
          </Link>
          {remove === b.id ? <>
            <Button size="sm" disabled={saving || !!retry} onClick={() => save({
              request_id:newRequestID(), expected_revision:list.revision, remove_id:b.id,
            })}>Подтвердить удаление</Button>
            <Button size="sm" onClick={() => setRemove(undefined)}>Отмена</Button>
          </> : <Button size="sm" disabled={saving || !!retry} onClick={() => setRemove(b.id)}
            aria-label={"Удалить закладку " + b.name}>Удалить</Button>}
        </li>)}</ul>
      </>}
    </dialog>
  </>;
}
