import { useEffect, useEffectEvent, useState } from "react";
import { api } from "@/shared/api/client";
import { fetchList, type List } from "./fetchLeaderboard";
import { leaderboardHref, type LeaderboardQuery } from "./query";

interface Answer {
  query: LeaderboardQuery;
  list: List | null;
}

export function useList(query: LeaderboardQuery) {
  const href = leaderboardHref(query);
  const [answer, setAnswer] = useState<Answer | null>(null);
  const [tries, setTries] = useState(1);

  const load = useEffectEvent(() => fetchList(api, query));
  const show = useEffectEvent((list: List | null) => {
    if (list?.entries.length === 0 && query.page > 1) {
      window.history.replaceState(null, "", leaderboardHref({ ...query, page: 1 }));
    } else {
      setAnswer({ query, list });
    }
  });
  useEffect(() => {
    let wanted = true;
    load()
      .catch(() => null)
      .then((list) => {
        if (wanted) show(list);
      });
    return () => {
      wanted = false;
    };
  }, [href, tries]);

  return {
    answer,
    loading: answer === null || leaderboardHref(answer.query) !== href,
    tryAgain: () => {
      setAnswer(null);
      setTries(tries + 1);
    },
  };
}
