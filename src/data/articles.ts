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
    updated: "2026-12-28",
    related: [
      "ticket-route-correction",
      "fare-reversal",
      "calculation-scope",
      "fare-test-cases",
    ],
    title: "JRの運賃の計算手順",
    category: "仕組み",
    description:
      "東京〜横浜の営業キロは28.8kmです。29kmに切り上げて運賃表の「26～30km」の欄を選びます。この欄の運賃530円を計算するときに使うのは、中央の28kmです。地方交通線や会社をまたぐ区間の運賃、学割の計算例も紹介します。",
  },
  {
    slug: "ticket-route-correction",
    published: "2026-12-03",
    updated: "2026-12-28",
    related: [
      "ordinary-ticket-fare",
      "calculation-scope",
      "ticket-pass-via",
      "fare-test-cases",
    ],
    title: "乗車券の経路補正の仕組み",
    category: "仕組み",
    description:
      "福山から山陽新幹線で岡山へ行き、伯備線の列車に乗り換えて総社へ向かうと、営業キロの合計は84.9kmです。運賃は倉敷〜岡山の往復分を差し引いた53.1kmで計算します。きっぷナビの「通常」と「補正禁止」で、どの特例を適用するかを比べます。",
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
    updated: "2026-12-28",
    related: [
      "popular-routes",
      "how-to-buy-split-pass",
    ],
    title: "きっぷナビで計算できる運賃と検索できる経路",
    category: "検証・計算範囲",
    description:
      "乗る路線が決まっていれば、経路を入力して運賃を調べたり、きっぷの分け方を比べたりできます。乗車駅と降車駅だけで経路も探せます。使える割引や検索の対象になる路線は、機能によって異なります。",
  },
  {
    slug: "fare-reversal",
    published: "2026-07-17",
    updated: "2026-12-28",
    related: [
      "ordinary-ticket-fare",
      "ticket-route-correction",
    ],
    title: "JRの運賃、一駅先までのほうが安くなるのはどんなとき？",
    category: "仕組み",
    description:
      "函館から鹿部経由で東森へ行くときは、一駅先の森まで乗車券を買うと380円安くなります。ほしみ〜南永山と名古屋〜豊橋では、運賃の調整で一駅先までと同額になります。",
  },
  {
    slug: "fare-test-cases",
    published: "2026-12-13",
    updated: "2026-12-28",
    related: [
      "ordinary-ticket-fare",
      "ticket-route-correction",
    ],
    title: "運賃計算プログラムを作ったら試してほしいテストケース",
    category: "検証・計算範囲",
    description:
      "天王寺〜宇治では、営業キロが4.1km長い経路のほうが50円安くなります。大久保〜秋葉原〜上野〜大宮などを含む12の例で、運賃表や特例を正しく選べているか、新幹線と在来線の経路の重複を判定できているかを確かめます。",
  },
  {
    slug: "ticket-pass-via",
    published: "2026-12-10",
    updated: "2026-12-28",
    related: ["ticket-route-correction", "ordinary-ticket-fare"],
    title: "乗車券と定期券の経由印字",
    category: "仕組み",
    description:
      "きっぷナビの通常モードで東京〜大宮を尾久経由と入力すると、乗車券の経由欄には「東北・山手・東北」と表示されます。館山〜勝浦の定期券では、内房線と外房線の境目から一駅先の「安房天津」が経由欄に載ります。",
  },
];
