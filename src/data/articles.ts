export const articles = [
  {
    slug: "what-is-split-ticket",
    published: "2026-07-17",
    updated: "2026-12-28",
    related: ["fare-reversal", "how-to-buy-split-ticket", "popular-routes"],
    title: "分割きっぷとは？ 東京〜横浜を蒲田で分ける例",
    category: "仕組み",
    description:
      "東京〜蒲田と蒲田〜横浜の乗車券を1枚ずつ買うと、通しで買うより10円安くなります。蒲田で降りずに横浜まで乗るにはどうすればよいか、旅行を取りやめるといくら戻るかを説明します。",
  },
  {
    slug: "popular-routes",
    published: "2026-07-17",
    updated: "2026-12-28",
    related: [
      "fare-reversal",
      "what-is-split-ticket",
      "how-split-search-works",
    ],
    title: "分割きっぷの計算例：どの駅で分けると、いくら変わる？",
    category: "検証・計算範囲",
    description:
      "東京〜横浜の乗車券は、蒲田で分けると10円安くなり、新橋で分けると160円高くなります。名古屋〜京都や新千歳空港〜札幌など、7区間について、分ける駅と乗車券ごとの金額を比べました。",
  },
  {
    slug: "calculation-scope",
    published: "2026-10-19",
    updated: "2026-12-28",
    related: [
      "popular-routes",
      "how-to-buy-split-pass",
      "how-auto-search-works",
      "how-split-search-works",
    ],
    title: "きっぷナビで計算できる運賃と検索できる経路",
    category: "検証・計算範囲",
    description:
      "乗る路線が決まっていれば、経路を入力して運賃を調べたり、きっぷの分け方を比べたりできます。乗車駅と降車駅だけで経路も探せます。使える割引や検索の対象になる路線は、機能によって異なります。",
  },
  {
    slug: "how-to-buy-split-ticket",
    published: "2026-07-17",
    updated: "2026-12-10",
    related: ["what-is-split-ticket", "popular-routes"],
    title: "えきねっとで分割乗車券を買う方法",
    category: "購入・利用",
    description:
      "東京から横浜までの乗車券を蒲田で分けて買うには、えきねっとで区間ごとに申し込み、乗る前に2枚とも受け取ります。申込み画面と実際のきっぷの写真で手順を紹介します。",
  },
  {
    slug: "how-to-buy-split-pass",
    published: "2026-07-17",
    updated: "2026-12-10",
    related: ["calculation-scope", "how-auto-search-works"],
    title: "モバイルSuicaで分割定期券を申し込む方法",
    category: "購入・利用",
    description:
      "東京〜小山の通勤定期券を南浦和で分けて買う例です。専用フォームで2区間の経路を申請し、アプリに表示された予約定期券の内容を確認して購入します。",
  },
  {
    slug: "fare-reversal",
    published: "2026-07-17",
    updated: "2026-12-28",
    related: [
      "ordinary-ticket-fare",
      "ticket-route-correction",
      "how-split-search-works",
    ],
    title: "JRの運賃、一駅先までのほうが安くなるのはどんなとき？",
    category: "仕組み",
    description:
      "函館から鹿部経由で東森へ行くときは、一駅先の森まで乗車券を買うと380円安くなります。ほしみ〜南永山と名古屋〜豊橋では、運賃の調整で一駅先までと同額になります。",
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
    slug: "ticket-pass-via",
    published: "2026-12-10",
    updated: "2026-12-28",
    related: ["ticket-route-correction", "ordinary-ticket-fare"],
    title: "乗車券と定期券の経由印字",
    category: "仕組み",
    description:
      "きっぷナビの通常モードで東京〜大宮を尾久経由と入力すると、乗車券の経由欄には「東北・山手・東北」と表示されます。館山〜勝浦の定期券では、内房線と外房線の境目から一駅先の「安房天津」が経由欄に載ります。",
  },
  {
    slug: "how-split-search-works",
    published: "2026-12-10",
    updated: "2026-12-28",
    related: [
      "how-auto-search-works",
      "ticket-route-correction",
      "calculation-scope",
    ],
    title:
      "経路入力検索の仕組み ― 京浜東北線の東京〜横浜はどこで分けると安い？",
    category: "仕組み",
    description:
      "東京から京浜東北線で横浜へ行くとき、分割回数や分割駅に制限がなければ、乗車券の買い方は8,192通りあります。途中駅までの最安額を使うと、105通りの計算で最も安い買い方が分かります。",
  },
  {
    slug: "ticket-route-candidates",
    published: "2026-12-23",
    updated: "2026-12-28",
    related: [
      "how-auto-search-works",
      "ticket-route-correction",
      "fare-reversal",
    ],
    title: "乗車券1枚の最安運賃をどう探す？ 経路を選ぶ9つの方法と例外",
    category: "仕組み",
    description:
      "国府津〜岡崎は、東海道本線を通るより御殿場線を回るほうが20円安くなります。きっぷナビがこうした経路をどう見つけるのか、広島・総社の両駅を経由する井原市〜児島の例も交えて説明します。",
  },
  {
    slug: "how-auto-search-works",
    published: "2026-12-11",
    updated: "2026-12-28",
    related: [
      "ticket-route-candidates",
      "how-split-search-works",
      "split-search-server-cost",
      "calculation-scope",
    ],
    title: "経路自動検索の仕組み ― 乗車駅と降車駅から分割駅をどう探す？",
    category: "仕組み",
    description:
      "東京〜郡山の乗車券は、最短経路で分けるより、0.9km遠回りして分けるほうが10円安くなります。経路自動検索では、乗車券と定期券で分割駅の探し方が異なります。",
  },
  {
    slug: "split-search-server-cost",
    published: "2026-12-10",
    updated: "2026-12-10",
    related: ["how-auto-search-works", "how-split-search-works"],
    title: "分割検索のサーバー費用を月0円に抑えられる理由",
    category: "仕組み",
    description:
      "東京〜横浜の乗車券を自動検索すると、サーバーは「東京・蒲田・横浜」と駅名を返します。乗車券ごとの運賃を計算し、合計520円と表示するのは、検索に使ったスマートフォンやパソコンです。",
  },
  {
    slug: "fare-test-cases",
    published: "2026-12-13",
    updated: "2026-12-28",
    related: [
      "ordinary-ticket-fare",
      "ticket-route-correction",
      "how-split-search-works",
    ],
    title: "運賃計算プログラムを作ったら試してほしいテストケース",
    category: "検証・計算範囲",
    description:
      "天王寺〜宇治では、営業キロが4.1km長い経路のほうが50円安くなります。大久保〜秋葉原〜上野〜大宮などを含む12の例で、運賃表や特例を正しく選べているか、新幹線と在来線の経路の重複を判定できているかを確かめます。",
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
    slug: "split-ticket-case-study",
    published: "2026-10-19",
    updated: "2026-12-03",
    related: ["merit-demerit", "popular-routes"],
    title: "分割きっぷで安くなる区間、安くならない区間",
    category: "検証・計算範囲",
    description:
      "東京〜品川を新橋で分けると150円高くなります。分けて得する区間と合わせて、通しの1枚と比べました。",
  },
];
