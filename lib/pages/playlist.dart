import 'dart:math' as math;

import 'package:flutter/widgets.dart';

import '../cover_color.dart';
import '../data.dart';
import '../l10n/l10n.dart';
import '../menus.dart';
import '../music/source.dart';
import '../sort_order.dart';
import '../state.dart';
import '../theme.dart';
import '../ui.dart';
import 'common.dart';
import 'library.dart' show HeartSmall;
import 'links.dart';

/// Content shown on the playlist page.
class PlaylistData {
  const PlaylistData({
    required this.name,
    required this.owner,
    required this.description,
    required this.cover,
    required this.rows,
    this.count = 0,
    this.from = '',
    this.tags = const [],
    this.editable = '',
    this.source = '',
    this.saved = false,
    this.onToggleSave,
  });

  /// The id in the source of the user's own playlist: enables "Remove from playlist" in the context menu. Empty for other people's playlists.
  final String editable;

  /// Source this playlist belongs to.
  final String source;

  final bool saved;
  final VoidCallback? onToggleSave;

  final String name, owner, description, cover;

  /// Each row: the song and its "Date added" text.
  final List<({Track track, String added})> rows;

  /// Song count reported by the source; when 0, the number of [rows].
  final int count;

  /// [AppState.queueFrom] when a song is double-clicked to play.
  final String from;
  final List<(String, String)> tags;

  int get total => count > 0 ? count : rows.length;
  int get seconds => rows.fold(0, (a, r) => a + r.track.seconds);

  PlaylistData copyWith({String? name}) => PlaylistData(
    name: name ?? this.name,
    owner: owner,
    description: description,
    cover: cover,
    rows: rows,
    count: count,
    from: from,
    tags: tags,
    editable: editable,
    source: source,
    saved: saved,
    onToggleSave: onToggleSave,
  );
}

class _PlEntry {
  const _PlEntry(this.id, this.track, this.added);
  final int id;
  final Track track;
  final String added;
}

/// Caches the expensive filtered/sorted row projection used by the playlist
/// page. [revision] must change whenever input membership, order, removal
/// state, or row content can change without changing [input] identity.
class PlaylistRowCache<T> {
  List<T>? _input;
  int? _revision;
  int? _sort;
  String? _locale;
  List<(T, String)>? _prepared;

  String? _query;
  List<T>? _rows;

  List<T> prepare({
    required List<T> input,
    required int revision,
    required String query,
    required int sort,
    required String locale,
    required String Function(T row) title,
    required String Function(T row) artist,
    required String Function(T row) album,
  }) {
    final q = query.trim().toLowerCase();
    final cached = _rows;
    if (cached != null &&
        identical(input, _input) &&
        revision == _revision &&
        q == _query &&
        sort == _sort &&
        locale == _locale) {
      return cached;
    }

    var prepared = _prepared;
    if (prepared == null ||
        !identical(input, _input) ||
        revision != _revision ||
        sort != _sort ||
        locale != _locale) {
      // Keep the lowercase search text and the expensive Pinyin ordering with
      // the unfiltered rows. Filtering a stably sorted list afterwards gives
      // the same order as sorting the filtered subset, while typing in the
      // filter box no longer repeats the sort.
      prepared = [
        for (final row in input)
          (row, '${title(row)} ${artist(row)} ${album(row)}'.toLowerCase()),
      ];
      if (sort == 1) sortByPinyin(prepared, (p) => title(p.$1));
      if (sort == 2) sortByPinyin(prepared, (p) => album(p.$1));
      _input = input;
      _revision = revision;
      _sort = sort;
      _locale = locale;
      _prepared = prepared;
    }

    final rows = [
      for (final (row, search) in prepared)
        if (q.isEmpty || search.contains(q)) row,
    ];
    _query = q;
    return _rows = rows;
  }
}

class PlaylistPage extends StatefulWidget {
  const PlaylistPage({super.key, required this.data, this.restorationKey = ''});
  final PlaylistData data;
  final String restorationKey;

  @override
  State<PlaylistPage> createState() => _PlaylistPageState();
}

class _PlaylistPageState extends State<PlaylistPage> {
  final _filter = TextEditingController();
  final _focus = FocusNode();
  late final ScrollController _tracksScroll;
  int _sort = 0;

  /// Rows in source order, with stable local ids so drag reordering keeps row
  /// state even when the same track appears more than once.
  var _entries = <_PlEntry>[];
  var _nextEntryId = 0;
  var _entriesRevision = 0;
  var _baseRowsRevision = -1;
  List<_PlEntry>? _baseRowsCache;
  final _rowCache = PlaylistRowCache<_PlEntry>();
  List<int>? _orderOverride;
  String? _nameOverride;
  bool _moving = false;
  bool _selecting = false;
  bool _batchBusy = false;
  final _selected = <int>{};

  /// Songs (keys) removed from the playlist this time; removed from the list right away.
  final _removed = <String>{};

  static bool _sameIds(List<int> a, List<int> b) {
    if (a.length != b.length) return false;
    for (var i = 0; i < a.length; i++) {
      if (a[i] != b[i]) return false;
    }
    return true;
  }

  void _syncEntries(List<({Track track, String added})> rows) {
    final incomingKeys = {for (final r in rows) r.track.key};
    _removed.removeWhere((k) => !incomingKeys.contains(k));

    // Match refreshed rows back to their stable ids by track key. Duplicate
    // copies of the same song are interchangeable for display purposes.
    final pools = <String, List<_PlEntry>>{};
    for (final e in _entries) {
      pools.putIfAbsent(e.track.key, () => []).add(e);
    }
    final matched = <_PlEntry>[];
    for (final r in rows) {
      final pool = pools[r.track.key];
      final id = pool != null && pool.isNotEmpty
          ? pool.removeAt(0).id
          : ++_nextEntryId;
      matched.add(_PlEntry(id, r.track, r.added));
    }

    final override = _orderOverride;
    if (override == null) {
      _entries = matched;
    } else {
      final byId = {for (final e in matched) e.id: e};
      final overrideIds = [
        for (final id in override)
          if (byId.containsKey(id)) id,
      ];
      final incomingIds = [for (final e in matched) e.id];
      if (_sameIds(incomingIds, overrideIds)) {
        // The freshly loaded source order caught up with the user's order.
        _orderOverride = null;
        _entries = matched;
      } else {
        final used = <int>{};
        final ordered = <_PlEntry>[];
        for (final id in overrideIds) {
          used.add(id);
          ordered.add(byId[id]!);
        }
        ordered.addAll(matched.where((e) => !used.contains(e.id)));
        _entries = ordered;
        _orderOverride = [for (final e in ordered) e.id];
      }
    }
    final present = {for (final e in _entries) e.id};
    _selected.removeWhere((id) => !present.contains(id));
    _entriesRevision++;
  }

  @override
  void initState() {
    super.initState();
    _syncEntries(widget.data.rows);
    _tracksScroll = widget.restorationKey.isEmpty
        ? ScrollController()
        : RestoredScrollController(
            store: context.appRead.scrollMemory,
            restorationKey: widget.restorationKey,
          );
    _focus.addListener(() => setState(() {}));
  }

  @override
  void didUpdateWidget(PlaylistPage oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (!identical(oldWidget.data.rows, widget.data.rows)) {
      _syncEntries(widget.data.rows);
    }
    if (_tracksScroll is RestoredScrollController &&
        widget.restorationKey.isNotEmpty) {
      _tracksScroll.retune(widget.restorationKey);
    }
  }

  @override
  void dispose() {
    _tracksScroll.dispose();
    _filter.dispose();
    _focus.dispose();
    super.dispose();
  }

  PlaylistData get _data =>
      widget.data.copyWith(name: _nameOverride ?? widget.data.name);

  List<_PlEntry> get _baseRows {
    final cached = _baseRowsCache;
    if (cached != null && _baseRowsRevision == _entriesRevision) return cached;
    final rows = [
      for (final e in _entries)
        if (!_removed.contains(e.track.key)) e,
    ];
    _baseRowsRevision = _entriesRevision;
    return _baseRowsCache = rows;
  }

  List<_PlEntry> _rowsFor(Locale locale) => _rowCache.prepare(
    input: _baseRows,
    revision: _entriesRevision,
    query: _filter.text,
    sort: _sort,
    locale: locale.toLanguageTag(),
    title: (r) => r.track.title,
    artist: (r) => r.track.artist,
    album: (r) => r.track.album,
  );

  bool get _canReorder {
    final s = context.appRead.sources[_data.source];
    return _data.editable.isNotEmpty &&
        !_selecting &&
        _removed.isEmpty &&
        _sort == 0 &&
        _filter.text.trim().isEmpty &&
        (s?.can(Op.movePlaylistTrack) ?? false);
  }

  void _writeOrder(List<int> ids) {
    final byId = {for (final e in _entries) e.id: e};
    final used = <int>{};
    final ordered = <_PlEntry>[];
    for (final id in ids) {
      final e = byId[id];
      if (e != null && used.add(id)) ordered.add(e);
    }
    ordered.addAll(_entries.where((e) => !used.contains(e.id)));
    _entries = ordered;
    _orderOverride = [for (final e in ordered) e.id];
    _entriesRevision++;
  }

  Future<void> _reorder(int oldIndex, int newIndex) async {
    if (!_canReorder || _moving) return;
    final base = _baseRows;
    if (oldIndex < 0 ||
        newIndex < 0 ||
        oldIndex >= base.length ||
        newIndex >= base.length) {
      return;
    }
    final before = [for (final e in base) e.id];
    final reordered = List<_PlEntry>.of(base);
    final row = reordered.removeAt(oldIndex);
    reordered.insert(newIndex, row);
    final after = [for (final e in reordered) e.id];
    final app = context.appRead;
    final d = _data;
    setState(() {
      _moving = true;
      _writeOrder(after);
    });
    final ok = await app.movePlaylistTrack(
      d.source,
      d.editable,
      oldIndex,
      newIndex,
    );
    if (!mounted) return;
    setState(() {
      _moving = false;
      if (!ok) _writeOrder(before);
    });
  }

  List<Track> _selectedTracks() => [
    for (final e in _baseRows)
      if (_selected.contains(e.id)) e.track,
  ];

  void _endSelection() {
    _selecting = false;
    _selected.clear();
  }

  void _queueSelected() {
    final app = context.appRead;
    final tracks = [
      for (final t in _selectedTracks())
        if (!(t.ref?.unavailable ?? false)) t,
    ];
    if (tracks.isEmpty) return;
    for (final t in tracks) {
      app.addToQueue(t);
    }
    showToast(context.l10n.toastTracksAddedToQueue(tracks.length));
    setState(_endSelection);
  }

  void _likeSelected() {
    final app = context.appRead;
    var count = 0;
    for (final t in _selectedTracks()) {
      if (!app.liked.contains(t.key)) {
        count++;
        app.toggleLike(t);
      }
    }
    if (count > 0) showToast(context.l10n.toastTracksLiked(count));
    setState(_endSelection);
  }

  Future<void> _removeSelected() async {
    if (_batchBusy) return;
    final app = context.appRead;
    final d = _data;
    final tracks = _selectedTracks();
    if (tracks.isEmpty) return;
    setState(() => _batchBusy = true);
    final ok = await app.removeTracksFromPlaylist(d.source, d.editable, tracks);
    if (!mounted) return;
    setState(() {
      _batchBusy = false;
      if (ok) {
        for (final t in tracks) {
          _removed.add(t.key);
        }
        _entriesRevision++;
        _endSelection();
      }
    });
  }

  Future<void> _rename() async {
    final d = _data;
    final name = await renamePlaylistFlow(
      context,
      source: d.source,
      id: d.editable,
      currentName: d.name,
    );
    if (name != null && mounted) setState(() => _nameOverride = name);
  }

  /// Plays this playlist from [t]; songs that can't be played are left out of the queue. For [shuffled] see [AppState.playList].
  void _play(Track? t, {bool? shuffled}) {
    final app = context.appRead;
    final d = _data;
    final ok = [
      for (final r in _baseRows)
        if (!(r.track.ref?.unavailable ?? false)) r.track,
    ];
    if (ok.isEmpty) return;
    app.playList(
      ok,
      start: t == null ? 0 : math.max(0, ok.indexOf(t)),
      name: d.name,
      from: d.from,
      shuffled: shuffled,
    );
  }

  Widget _dragProxy(Widget child, int index, Animation<double> animation) {
    return AnimatedBuilder(
      animation: animation,
      builder: (_, child) {
        final t = Curves.easeOut.transform(animation.value);
        return Transform.scale(
          scale: 1 + t * 0.015,
          child: Container(
            decoration: squircle(
              12,
              color: P.surface,
              shadows: [
                BoxShadow(
                  color: ba(0.35),
                  blurRadius: 28,
                  offset: const Offset(0, 10),
                ),
              ],
            ),
            child: child,
          ),
        );
      },
      child: child,
    );
  }

  Widget _row(List<_PlEntry> rows, int i, {required bool reorderable}) {
    final row = rows[i];
    final selected = _selected.contains(row.id);
    return Padding(
      key: ValueKey(row.id),
      padding: const EdgeInsets.only(bottom: 4),
      child: FadeIn(
        delay: math.min(i, 20) * 20,
        child: _PlRowView(
          i: i,
          track: row.track,
          added: row.added,
          onPlay: () => _play(row.track),
          playlist: _data.editable,
          onRemoved: () => setState(() {
            _removed.add(row.track.key);
            _entriesRevision++;
          }),
          selecting: _selecting,
          selected: selected,
          onToggleSelected: () => setState(() {
            selected ? _selected.remove(row.id) : _selected.add(row.id);
          }),
          reorderHandle: reorderable
              ? ReorderableDragStartListener(
                  index: i,
                  enabled: !_moving,
                  child: const _DragGrip(),
                )
              : null,
        ),
      ),
    );
  }

  int? _rowIndex(Key key, List<_PlEntry> rows) {
    if (key is! ValueKey<int>) return null;
    final i = rows.indexWhere((e) => e.id == key.value);
    return i < 0 ? null : i;
  }

  Widget _trackList(List<_PlEntry> rows) {
    const padding = EdgeInsets.only(top: 11, bottom: 200);
    if (!_canReorder) {
      return ListView.builder(
        controller: _tracksScroll,
        padding: padding,
        itemCount: rows.length,
        itemBuilder: (_, i) => _row(rows, i, reorderable: false),
      );
    }
    return CustomScrollView(
      controller: _tracksScroll,
      slivers: [
        SliverPadding(
          padding: padding,
          sliver: SliverReorderableList(
            itemCount: rows.length,
            itemExtent: 56,
            itemBuilder: (_, i) => _row(rows, i, reorderable: true),
            findChildIndexCallback: (key) => _rowIndex(key, rows),
            onReorderItem: _reorder,
            proxyDecorator: _dragProxy,
          ),
        ),
      ],
    );
  }

  Widget _selectionBar(BuildContext context) {
    final l = context.l10n;
    final app = context.appRead;
    final count = _selected.length;
    final active = count > 0 && !_batchBusy;
    final source = app.sources[_data.source];
    final canLike = source?.can(Op.like) ?? false;
    final canRemove =
        _data.editable.isNotEmpty &&
        (source?.can(Op.removeFromPlaylist) ?? false);
    return Container(
      height: 56,
      padding: const EdgeInsets.symmetric(horizontal: 10),
      decoration: squircle(
        28,
        color: P.floating,
        shadows: [
          BoxShadow(
            color: ba(0.35),
            blurRadius: 36,
            offset: const Offset(0, 12),
          ),
        ],
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          Padding(
            padding: const EdgeInsets.symmetric(horizontal: 12),
            child: tx(
              l.playlistSelectedCount(count),
              13,
              w: w700,
              c: count == 0 ? P.faint : P.ink,
              tnum: true,
            ),
          ),
          IconBtn(
            'queue',
            size: BtnSize.s,
            tip: l.menuAddToQueue,
            enabled: active,
            onTap: _queueSelected,
          ),
          if (canLike) ...[
            const SizedBox(width: 6),
            IconBtn(
              'heart',
              size: BtnSize.s,
              tip: l.actionLike,
              enabled: active,
              onTap: _likeSelected,
            ),
          ],
          if (canRemove) ...[
            const SizedBox(width: 6),
            IconBtn(
              'trash',
              size: BtnSize.s,
              tip: l.menuRemoveFromPlaylist,
              fg: heart,
              enabled: active,
              onTap: () => _removeSelected(),
            ),
          ],
          const SizedBox(width: 6),
          IconBtn(
            'close',
            size: BtnSize.s,
            tip: l.actionCancel,
            onTap: () => setState(_endSelection),
          ),
        ],
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final app = context.app;
    final l = context.l10n;
    final rows = _rowsFor(Localizations.localeOf(context));
    final source = app.sources[_data.source];
    final own = _data.editable.isNotEmpty;
    final canRename = own && (source?.can(Op.renamePlaylist) ?? false);
    final canDelete = own && (source?.can(Op.deletePlaylist) ?? false);
    return Stack(
      children: [
        Positioned(left: 40, top: 20, child: BackBtn(onTap: app.back)),
        Positioned(
          left: 40,
          top: 84,
          child: FadeIn(
            dy: 20,
            child: _Panel(
              data: _data,
              onPlay: () => _play(null, shuffled: false),
              onShuffle: () => _play(null, shuffled: true),
              onRename: canRename ? _rename : null,
              onDelete: canDelete
                  ? () => deletePlaylistFlow(
                      context,
                      source: _data.source,
                      id: _data.editable,
                      name: _data.name,
                    )
                  : null,
            ),
          ),
        ),
        Positioned(
          left: 412,
          right: 40,
          top: 84,
          bottom: 0,
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              SizedBox(
                height: 40,
                child: Row(
                  children: [
                    GestureDetector(
                      onTap: _focus.requestFocus,
                      child: AnimatedContainer(
                        duration: fast,
                        width: 240,
                        height: 40,
                        padding: const EdgeInsets.symmetric(horizontal: 16),
                        decoration: squircle(
                          20,
                          color: P.dark
                              ? (_focus.hasFocus ? wa(0.12) : wa(0.08))
                              : (_focus.hasFocus ? ba(0.10) : ba(0.06)),
                        ),
                        child: Row(
                          children: [
                            Ico('search', size: 16, color: P.faint),
                            const SizedBox(width: 10),
                            Expanded(
                              child: InputBox(
                                controller: _filter,
                                focusNode: _focus,
                                placeholder: l.playlistSearchPlaceholder,
                                onChanged: (_) => setState(() {}),
                              ),
                            ),
                            if (_filter.text.isNotEmpty)
                              Tap(
                                onTap: () => setState(_filter.clear),
                                builder: (_, h, _) => Ico(
                                  'close',
                                  size: 16,
                                  color: h ? P.ink : P.faint,
                                ),
                              ),
                          ],
                        ),
                      ),
                    ),
                    const Spacer(),
                    IconBtn(
                      _selecting ? 'check-circle' : 'check',
                      tip: _selecting ? l.actionDone : l.actionSelect,
                      onTap: () => setState(() {
                        _selecting ? _endSelection() : _selecting = true;
                      }),
                    ),
                    const SizedBox(width: 10),
                    TextTabs(
                      labels: [l.sortDefault, l.sortTitleAZ, l.sortAlbumAZ],
                      selected: _sort,
                      onChanged: (i) => setState(() => _sort = i),
                    ),
                  ],
                ),
              ),
              const SizedBox(height: 20),
              Padding(
                padding: const EdgeInsets.symmetric(horizontal: 12),
                child: Row(
                  children: [
                    SizedBox(
                      width: 32,
                      child: tx('#', 12, w: w700, c: P.faint),
                    ),
                    SizedBox(
                      width: 336,
                      child: tx(l.playlistColTitle, 12, w: w700, c: P.faint),
                    ),
                    SizedBox(
                      width: 240,
                      child: tx(l.playlistColAlbum, 12, w: w700, c: P.faint),
                    ),
                    tx(l.playlistColAdded, 12, w: w700, c: P.faint),
                    const Spacer(),
                    Ico('clock', size: 16, color: P.faint),
                  ],
                ),
              ),
              const SizedBox(height: 7),
              Container(height: 1, color: P.line),
              Expanded(
                child: LayoutBuilder(
                  builder: (context, box) => OverflowBox(
                    alignment: Alignment.topCenter,
                    maxWidth: box.maxWidth + 16,
                    minWidth: box.maxWidth + 16,
                    child: rows.isEmpty
                        ? Padding(
                            padding: const EdgeInsets.fromLTRB(28, 51, 0, 0),
                            child: tx(
                              _filter.text.isEmpty
                                  ? l.playlistEmpty
                                  : l.playlistNoMatch(_filter.text),
                              14,
                              w: w600,
                              c: P.faint,
                            ),
                          )
                        : ScrollEdgeFade(
                            fadeStart: false,
                            child: _trackList(rows),
                          ),
                  ),
                ),
              ),
              if (_selecting)
                Padding(
                  padding: const EdgeInsets.fromLTRB(12, 10, 12, 20),
                  child: Center(child: _selectionBar(context)),
                ),
            ],
          ),
        ),
      ],
    );
  }
}

class _Panel extends StatelessWidget {
  const _Panel({
    required this.data,
    required this.onPlay,
    required this.onShuffle,
    this.onRename,
    this.onDelete,
  });
  final PlaylistData data;
  final VoidCallback onPlay;
  final VoidCallback onShuffle;
  final VoidCallback? onRename;
  final VoidCallback? onDelete;

  @override
  Widget build(BuildContext context) {
    final d = data;
    // Panel background is taken from the playlist cover
    return CoverTone(
      coverId: d.cover,
      builder: (context, pal) => _body(context, pal),
    );
  }

  Widget _body(BuildContext context, CoverPalette pal) {
    final l = context.l10n;
    final d = data;
    final meta = d.owner.isNotEmpty ? d.owner : l.countTracks(d.total);
    // Title is at most three lines; past two lines the description loses two lines, so the play button isn't pushed down
    final titleLines = _lines(d.name, _titleStyle, 294, 3);
    final base = d.tags.isEmpty ? 5 : 3;
    final descLines = titleLines > 2 ? math.max(1, base - 2) : base;
    // Card height floats slightly with the content: the button is 24 from the bottom, same as from the left
    return Container(
      width: 340,
      constraints: const BoxConstraints(minHeight: 600),
      padding: const EdgeInsets.all(20),
      decoration: squircle(32, color: pal.deep),
      child: IntrinsicHeight(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Container(
              decoration: squircle(
                16,
                shadows: [
                  BoxShadow(
                    color: ba(0.33),
                    blurRadius: 32,
                    offset: const Offset(0, 12),
                    spreadRadius: -8,
                  ),
                ],
              ),
              child: Cover(d.cover, w: 300, h: 300, r: 16),
            ),
            Expanded(
              child: Padding(
                padding: const EdgeInsets.symmetric(horizontal: 4),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    const SizedBox(height: 24),
                    tx(l.tabPlaylists, 13, w: w700, f: F.semi, c: wa(0.6)),
                    const SizedBox(height: 8),
                    Transform.translate(
                      offset: const Offset(-2, 0),
                      child: CjkText(
                        d.name,
                        maxLines: 3,
                        overflow: TextOverflow.ellipsis,
                        style: _titleStyle,
                      ),
                    ),
                    const SizedBox(height: 12),
                    Row(
                      children: [
                        Container(
                          width: 24,
                          height: 24,
                          alignment: Alignment.center,
                          decoration: const BoxDecoration(
                            color: Color(0xFF6A3FB5),
                            shape: BoxShape.circle,
                          ),
                          child: tx(
                            d.owner.isEmpty ? '?' : d.owner.characters.first,
                            11,
                            w: w800,
                            c: white,
                          ),
                        ),
                        const SizedBox(width: 8),
                        tx(meta, 13, w: w600, c: wa(0.75)),
                      ],
                    ),
                    if (d.description.isNotEmpty) ...[
                      const SizedBox(height: 16),
                      _Description(
                        text: d.description,
                        title: d.name,
                        lines: descLines,
                      ),
                    ],
                    if (d.tags.isNotEmpty) const SizedBox(height: 20),
                    Row(
                      children: [
                        for (final (i, t) in d.tags.indexed) ...[
                          if (i > 0) const SizedBox(width: 8),
                          Tap(
                            onTap: () => showToast(
                              l.playlistTagCount(t.$1, int.tryParse(t.$2) ?? 0),
                            ),
                            builder: (_, h, _) => AnimatedContainer(
                              duration: fast,
                              height: 30,
                              padding: const EdgeInsets.symmetric(
                                horizontal: 12,
                              ),
                              decoration: squircle(
                                15,
                                color: ba(h ? 0.35 : 0.2),
                              ),
                              child: Row(
                                mainAxisSize: MainAxisSize.min,
                                children: [
                                  tx(t.$1, 13, w: w700, f: F.semi, c: white),
                                  const SizedBox(width: 6),
                                  tx(t.$2, 12, w: w600, c: wa(0.6)),
                                ],
                              ),
                            ),
                          ),
                        ],
                      ],
                    ),
                    const SizedBox(height: 24),
                    const Spacer(),
                    Padding(
                      padding: const EdgeInsets.only(bottom: 4),
                      child: Row(
                        children: [
                          PlayPill(onCover: true, onTap: onPlay),
                          const SizedBox(width: 10),
                          RoundBtn(
                            icon: 'shuffle',
                            tip: l.actionShuffle,
                            onCover: true,
                            onTap: (_) => onShuffle(),
                          ),
                          if (d.onToggleSave != null) ...[
                            const SizedBox(width: 10),
                            RoundBtn(
                              icon: d.saved ? 'heart-filled' : 'heart',
                              tip: d.saved
                                  ? l.actionUnsave
                                  : l.actionSavePlaylist,
                              onCover: true,
                              on: d.saved,
                              onTap: (_) => d.onToggleSave!(),
                            ),
                          ],
                          const SizedBox(width: 10),
                          RoundBtn(
                            icon: 'more',
                            tip: l.actionMore,
                            onCover: true,
                            onTap: (ctx) => menuBelow(
                              ctx,
                              playlistMenu(
                                ctx,
                                title: d.name,
                                meta: meta,
                                cover: d.cover,
                                onPlay: () async => onPlay(),
                                saved: d.saved,
                                onToggleSave: d.onToggleSave,
                                onRename: onRename,
                                onDelete: onDelete,
                              ),
                            ),
                          ),
                        ],
                      ),
                    ),
                  ],
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

final _titleStyle = ts(34, w: w900, f: F.wide, c: white, h: 1.1);

/// How many lines [text] takes in [style] at [width], at most [max].
int _lines(String text, TextStyle style, double width, int max) {
  final tp = TextPainter(
    text: cjkSpan(text, style),
    textDirection: TextDirection.ltr,
    maxLines: max,
  )..layout(maxWidth: width);
  final n = tp.computeLineMetrics().length;
  tp.dispose();
  return n.clamp(1, max);
}

/// Playlist description: over [lines] lines it's collapsed with an ellipsis; tap to see the full text in a dialog.
class _Description extends StatelessWidget {
  const _Description({
    required this.text,
    required this.title,
    required this.lines,
  });
  final String text, title;
  final int lines;

  static const width = 292.0;

  @override
  Widget build(BuildContext context) {
    final style = ts(14, w: w500, c: wa(0.75), h: 22 / 14);
    final tp = TextPainter(
      text: cjkSpan(text, style),
      textDirection: TextDirection.ltr,
      maxLines: lines,
    )..layout(maxWidth: width);
    final cut = tp.didExceedMaxLines;
    tp.dispose();
    Widget body(bool h) => SizedBox(
      width: width,
      child: CjkText(
        text,
        maxLines: lines,
        overflow: TextOverflow.ellipsis,
        style: cut && h ? style.copyWith(color: white) : style,
      ),
    );
    if (!cut) return body(false);
    return Tap(
      tip: context.l10n.actionViewFullText,
      onTap: () => showTextDialog(context, title, text),
      builder: (_, h, _) => body(h),
    );
  }
}

class _PlRowView extends StatelessWidget {
  const _PlRowView({
    required this.i,
    required this.track,
    required this.added,
    required this.onPlay,
    this.playlist = '',
    this.onRemoved,
    this.selecting = false,
    this.selected = false,
    this.onToggleSelected,
    this.reorderHandle,
  });
  final int i;
  final Track track;
  final String added;
  final VoidCallback onPlay;
  final String playlist;
  final VoidCallback? onRemoved;
  final bool selecting;
  final bool selected;
  final VoidCallback? onToggleSelected;
  final Widget? reorderHandle;

  @override
  Widget build(BuildContext context) {
    final app = context.app;
    final r = track;
    final off = track.ref?.unavailable ?? false;
    final current = app.track.key == track.key;
    final liked = app.liked.contains(track.key);
    void play() => current ? app.togglePlay() : onPlay();
    return Tap(
      onTap: selecting ? onToggleSelected : null,
      onDoubleTap: selecting || off ? null : play,
      onMenu: (p) => showMenu(
        context,
        p,
        trackMenu(context, track, playlist: playlist, onRemoved: onRemoved),
      ),
      builder: (_, h, _) => AnimatedContainer(
        duration: fast,
        height: 52,
        padding: const EdgeInsets.symmetric(horizontal: 20),
        decoration: squircle(
          12,
          color: selected
              ? accent.withValues(alpha: 0.14)
              : (current || h ? P.surface : P.surface.withValues(alpha: 0)),
          side: selected
              ? BorderSide(color: accent.withValues(alpha: 0.45))
              : null,
        ),
        child: Row(
          children: [
            if (selecting)
              SizedBox(
                width: 32,
                height: double.infinity,
                child: Align(
                  alignment: Alignment.centerLeft,
                  child: Container(
                    width: 20,
                    height: 20,
                    decoration: BoxDecoration(
                      shape: BoxShape.circle,
                      color: selected ? accent : null,
                      border: Border.all(
                        color: selected ? accent : P.faint,
                        width: 1.5,
                      ),
                    ),
                    child: selected
                        ? Center(child: Ico('check', size: 16, color: white))
                        : null,
                  ),
                ),
              )
            else
              RowIndex(
                n: i + 1,
                hover: h && !off,
                current: current,
                playing: app.playing,
                onTap: off ? null : play,
              ),
            Cover(r.cover, w: 40, h: 40, r: 6),
            const SizedBox(width: 12),
            SizedBox(
              width: 272,
              child: Column(
                mainAxisAlignment: MainAxisAlignment.center,
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  tx(
                    r.title,
                    15,
                    w: w700,
                    c: current ? accent : (off ? P.faint : P.ink),
                  ),
                  const SizedBox(height: 5),
                  LinkText(
                    joinLinks([artistLinks(app, track)]),
                    style: ts(12, w: w500, c: P.muted),
                  ),
                ],
              ),
            ),
            const SizedBox(width: 12),
            SizedBox(
              width: 228,
              child: LinkText(
                albumLinks(app, track),
                style: ts(13, w: w500, c: P.muted),
              ),
            ),
            const SizedBox(width: 12),
            tx(added, 13, w: w500, c: P.faint),
            const Spacer(),
            // Liked songs always show a red heart; others show an outlined heart only on hover
            if (h || liked) ...[
              HeartSmall(liked: liked, onTap: () => app.toggleLike(track)),
              const SizedBox(width: 8),
            ],
            tx(r.dur, 13, w: w600, c: P.faint, tnum: true),
            if (reorderHandle != null) ...[
              const SizedBox(width: 8),
              Opacity(opacity: h ? 1 : 0.45, child: reorderHandle!),
            ],
          ],
        ),
      ),
    );
  }
}

/// Six-dot desktop drag grip shown at the trailing edge of reorderable rows.
class _DragGrip extends StatelessWidget {
  const _DragGrip();

  @override
  Widget build(BuildContext context) {
    Widget dot() => Container(
      width: 3,
      height: 3,
      decoration: BoxDecoration(color: P.faint, shape: BoxShape.circle),
    );
    return MouseRegion(
      cursor: SystemMouseCursors.grab,
      child: SizedBox(
        width: 20,
        height: 32,
        child: Column(
          mainAxisAlignment: MainAxisAlignment.center,
          children: [
            for (var row = 0; row < 3; row++) ...[
              if (row > 0) const SizedBox(height: 4),
              Row(
                mainAxisAlignment: MainAxisAlignment.center,
                children: [dot(), const SizedBox(width: 4), dot()],
              ),
            ],
          ],
        ),
      ),
    );
  }
}
