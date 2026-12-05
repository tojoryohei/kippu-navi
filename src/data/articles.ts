export const articles = [
  {
    slug: "what-is-split-ticket",
    published: "2026-07-17",
    updated: "2026-12-03",
    related: ["jr-fare-system", "how-to-buy-split-ticket"],
    title: "分割きっぷの仕組みと通し購入との違い",
    category: "仕組み",
    description:
      "東京から横浜へ。蒲田で乗車券を分けると10円安くなります。蒲田で降りる必要はあるのでしょうか。",
  },
  {
    slug: "ordinary-ticket-fare",
    published: "2026-12-03",
    updated: "2026-12-03",
    related: ["ticket-route-correction", "jr-fare-system", "calculation-scope"],
    title: "JRの普通乗車券の運賃を計算する手順",
    category: "仕組み",
    description:
      "東京〜横浜の営業キロは28.8kmです。どの運賃表を使い、端数をどう処理すると530円になるのか。地方交通線や会社をまたぐ区間、学割の計算例も紹介します。",
  },
  {
    slug: "ticket-route-correction",
    published: "2026-12-03",
    updated: "2026-12-03",
    related: ["ordinary-ticket-fare", "calculation-scope"],
    title: "普通乗車券の経路補正の仕組み",
    category: "仕組み",
    description:
      "米原方面から新幹線に乗り京都で乗り換えて大津京へ向かうとき、なぜ山科〜京都の往復分を差し引くのでしょうか。きっぷナビの「通常」と「補正禁止」で、どの区間を運賃に含めるかを比べます。",
  },
  {
    slug: "jr-fare-system",
    published: "2026-07-17",
    updated: "2026-12-03",
    related: [
      "ordinary-ticket-fare",
      "popular-routes",
      "split-ticket-case-study",
    ],
    title: "JR運賃の仕組みと会社・区間による違い",
    category: "仕組み",
    description:
      "東京〜横浜は530円。蒲田で2枚に分けると、同じ区間を乗るのにどうして10円安くなるのでしょうか。",
  },
  {
    slug: "how-to-buy-split-ticket",
    published: "2026-07-17",
    updated: "2026-12-03",
    related: ["what-is-split-ticket", "merit-demerit"],
    title: "分割乗車券の購入ガイド（えきねっと編）",
    category: "購入・利用",
    description:
      "東京〜蒲田の申込み画面と券面を例に、2枚の乗車券を乗車前にそろえる手順を紹介します。",
  },
  {
    slug: "how-to-buy-split-pass",
    published: "2026-07-17",
    updated: "2026-12-03",
    related: ["calculation-scope"],
    title: "分割定期券の購入ガイド（申請フォーム・アプリの入力例）",
    category: "購入・利用",
    description:
      "東京〜小山を南浦和で分けるとき、申請フォームにどう書くか。入力例とアプリに届く予約定期券を見比べられます。",
  },
  {
    slug: "merit-demerit",
    published: "2026-07-17",
    updated: "2026-12-03",
    related: ["how-to-buy-split-ticket", "split-ticket-case-study"],
    title: "分割きっぷのメリットと利用上の注意",
    category: "購入・利用",
    description:
      "東京〜横浜は、蒲田で乗車券を分けると10円安くなります。旅行を取りやめた場合の払い戻し額も、通しの1枚と比べます。",
  },
  {
    slug: "popular-routes",
    published: "2026-07-17",
    updated: "2026-12-03",
    related: ["jr-fare-system", "split-ticket-case-study"],
    title: "中京・関西・北海道の5区間で分割運賃を比較",
    category: "検証・計算範囲",
    description:
      "名古屋〜京都は7枚で120円差、新千歳空港〜札幌は2枚で60円差。どの駅で分けるとその金額になるのか、乗車券ごとの内訳を示します。",
  },
  {
    slug: "split-ticket-case-study",
    published: "2026-10-19",
    updated: "2026-12-03",
    related: ["merit-demerit", "popular-routes"],
    title: "分割きっぷで安くなる区間、安くならない区間",
    category: "検証・計算範囲",
    description:
      "東京〜品川を新橋で分けると150円高くなります。分けて得する区間と合わせて、通しの1枚と比べました。",
  },
  {
    slug: "calculation-scope",
    published: "2026-10-19",
    updated: "2026-12-03",
    related: ["split-ticket-case-study", "how-to-buy-split-pass"],
    title: "きっぷナビの計算対象と購入前の確認事項",
    category: "検証・計算範囲",
    description:
      "自動検索はどこまで迂回するのか、乗る経路が決まっていたらどの検索を使うのか。穂積〜高蔵寺を例に説明します。",
  },
];
