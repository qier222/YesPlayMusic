// ignore: unused_import
import 'package:intl/intl.dart' as intl;

import 'app_localizations.dart';

// ignore_for_file: type=lint

/// The translations for Portuguese (`pt`).
class AppLocalizationsPt extends AppLocalizations {
  AppLocalizationsPt([String locale = 'pt']) : super(locale);

  @override
  String get navHome => 'Início';

  @override
  String get navDiscover => 'Explorar';

  @override
  String get navLibrary => 'Biblioteca';

  @override
  String get navSearch => 'Buscar';

  @override
  String get navSearchPage => 'Buscar';

  @override
  String get navSettings => 'Configurações';

  @override
  String get navProfile => 'Perfil';

  @override
  String get actionPlay => 'Tocar';

  @override
  String get actionPause => 'Pausar';

  @override
  String get actionPlayAll => 'Tocar tudo';

  @override
  String get actionShuffle => 'Aleatório';

  @override
  String get actionNext => 'Próxima';

  @override
  String get actionPrev => 'Anterior';

  @override
  String get actionLike => 'Curtir';

  @override
  String get actionUnlike => 'Descurtir';

  @override
  String get actionSaveAlbum => 'Salvar álbum';

  @override
  String get actionSavePlaylist => 'Salvar playlist';

  @override
  String get actionUnsave => 'Remover da biblioteca';

  @override
  String get actionFollow => 'Seguir';

  @override
  String get actionFollowing => 'Seguindo';

  @override
  String get actionUnfollow => 'Deixar de seguir';

  @override
  String get actionMore => 'Mais';

  @override
  String get actionBack => 'Voltar';

  @override
  String get actionClose => 'Fechar';

  @override
  String get windowMinimize => 'Minimizar';

  @override
  String get windowMaximize => 'Maximizar';

  @override
  String get windowRestore => 'Restaurar tamanho';

  @override
  String get actionCancel => 'Cancelar';

  @override
  String get actionConfirm => 'OK';

  @override
  String get actionClear => 'Limpar';

  @override
  String get actionClearShort => 'Limpar';

  @override
  String get actionRetry => 'Tentar novamente';

  @override
  String get actionOpen => 'Abrir';

  @override
  String get actionSave => 'Salvar';

  @override
  String get actionSaving => 'Salvando…';

  @override
  String get actionDone => 'Concluir';

  @override
  String get actionApply => 'Aplicar';

  @override
  String get actionCopy => 'Copiar';

  @override
  String get actionReset => 'Redefinir';

  @override
  String get actionAdd => 'Adicionar';

  @override
  String get actionSelect => 'Selecionar';

  @override
  String get actionAll => 'Tudo';

  @override
  String get actionCollapse => 'Recolher';

  @override
  String get actionExpandAllCategories => 'Todas as categorias';

  @override
  String get actionPrevPage => 'Página anterior';

  @override
  String get actionNextPage => 'Próxima página';

  @override
  String get actionViewFullText => 'Ler mais';

  @override
  String get actionShow => 'Mostrar';

  @override
  String get actionHide => 'Ocultar';

  @override
  String get actionReload => 'Recarregar';

  @override
  String get actionInstall => 'Instalar';

  @override
  String get actionUpdate => 'Atualizar';

  @override
  String get actionUninstall => 'Desinstalar';

  @override
  String get actionEnable => 'Ativar';

  @override
  String get actionSignIn => 'Entrar';

  @override
  String get actionSignOut => 'Sair';

  @override
  String get actionManageSources => 'Gerenciar fontes';

  @override
  String get actionManagePlugins => 'Gerenciar plugins';

  @override
  String get actionGoSearch => 'Ir para Busca';

  @override
  String get actionLoadMore => 'Carregar mais';

  @override
  String get stateLoading => 'Carregando…';

  @override
  String get stateLoadingShort => 'Carregando…';

  @override
  String get stateLoadFailed => 'Falha ao carregar';

  @override
  String get stateCouldNotLoad => 'Não foi possível carregar';

  @override
  String get stateSigningIn => 'Entrando…';

  @override
  String get stateSigningInShort => 'Entrando…';

  @override
  String get stateSignedIn => 'Conectado';

  @override
  String get stateNotSignedIn => 'Desconectado';

  @override
  String get stateNone => 'Nenhum';

  @override
  String get statePleaseSelect => 'Selecionar';

  @override
  String get stateCopied => 'Copiado';

  @override
  String get stateSaved => 'Salvo';

  @override
  String stateSaveFailed(String error) {
    return 'Falha ao salvar: $error';
  }

  @override
  String get miniShuffleOn => 'Aleatório: ativado';

  @override
  String get miniRepeatOn => 'Repetir lista';

  @override
  String get miniRepeatOne => 'Repetir faixa';

  @override
  String get miniRepeatOff => 'Não repetir';

  @override
  String get miniQueue => 'Fila';

  @override
  String get miniOpenNowPlaying => 'Abrir Tocando agora';

  @override
  String get miniMute => 'Silenciar';

  @override
  String get npTitle => 'Tocando agora';

  @override
  String get npComments => 'Comentários';

  @override
  String get npSimilar => 'Semelhantes';

  @override
  String npSimilarTo(String title) {
    return 'Semelhantes a $title';
  }

  @override
  String get npNoSimilar => 'Nenhuma música semelhante encontrada';

  @override
  String get npUpNext => 'A seguir';

  @override
  String get npQueueEmpty => 'Não há mais músicas na fila';

  @override
  String get npFromPrefix => 'De ';

  @override
  String get npViewAlbum => 'Ver álbum';

  @override
  String get npViewArtist => 'Ver artista';

  @override
  String get menuPlayNext => 'Tocar a seguir';

  @override
  String get menuAddedNext => 'Tocará a seguir';

  @override
  String get menuAddToQueue => 'Adicionar à fila';

  @override
  String get menuAddedToQueue => 'Adicionada à fila';

  @override
  String get menuAddToPlaylist => 'Adicionar à playlist';

  @override
  String get menuCreatePlaylist => 'Nova playlist';

  @override
  String get menuPlaylistNamePlaceholder => 'Nome da playlist';

  @override
  String get menuCreateAndAdd => 'Criar e adicionar';

  @override
  String get menuPlaySimilar => 'Tocar semelhantes';

  @override
  String get menuDislike => 'Não gostei';

  @override
  String get menuRemoveFromPlaylist => 'Remover da playlist';

  @override
  String get menuRenamePlaylist => 'Renomear playlist';

  @override
  String get menuDeletePlaylist => 'Excluir playlist';

  @override
  String get shortcutGroupPlayback => 'Reprodução';

  @override
  String get shortcutGroupUi => 'Interface';

  @override
  String get shortcutGroupMediaKeys => 'Teclas de mídia';

  @override
  String get shortcutPlayPause => 'Tocar / Pausar';

  @override
  String get shortcutSpaceKey => 'Espaço';

  @override
  String get shortcutSeekForward => 'Avançar 5s';

  @override
  String get shortcutSeekBackward => 'Retroceder 5s';

  @override
  String get shortcutVolumeUp => 'Aumentar volume';

  @override
  String get shortcutVolumeDown => 'Diminuir volume';

  @override
  String get shortcutMute => 'Silenciar';

  @override
  String get shortcutRepeat => 'Modo de repetição';

  @override
  String get shortcutLikeCurrent => 'Curtir faixa atual';

  @override
  String get shortcutDismissOverlay => 'Fechar Tocando agora / janela';

  @override
  String get shortcutBack => 'Voltar';

  @override
  String get shortcutForward => 'Avançar';

  @override
  String get shortcutSwitchTab => 'Alternar aba lateral';

  @override
  String get shortcutKeyRangeTo => 'a';

  @override
  String get shortcutMediaKeysLabel =>
      'Teclas de mídia do teclado e botões do fone';

  @override
  String get shortcutTypingHintMac =>
      'Ao digitar, apenas ⌘F e Esc ficam ativos';

  @override
  String get shortcutTypingHintOther =>
      'Ao digitar, apenas Ctrl+F e Esc ficam ativos';

  @override
  String get menuBarSettings => 'Configurações…';

  @override
  String get menuBarView => 'Visualizar';

  @override
  String get menuBarWindow => 'Janela';

  @override
  String get swatchLilac => 'Lilás';

  @override
  String get swatchSky => 'Céu';

  @override
  String get swatchMint => 'Menta';

  @override
  String get swatchSun => 'Sol';

  @override
  String get swatchRose => 'Rosa';

  @override
  String get swatchFlame => 'Chama';

  @override
  String get settingsGeneral => 'Geral';

  @override
  String get settingsShortcuts => 'Atalhos';

  @override
  String get settingsPlugins => 'Plugins';

  @override
  String get settingsAbout => 'Sobre';

  @override
  String get settingsAppearance => 'Aparência';

  @override
  String get settingsLyrics => 'Letras';

  @override
  String get settingsPlayback => 'Reprodução';

  @override
  String get settingsStorage => 'Armazenamento';

  @override
  String get settingsAccentColor => 'Cor de destaque';

  @override
  String get settingsLanguage => 'Idioma';

  @override
  String get settingsLibraryDefaultPage => 'Página inicial da Biblioteca';

  @override
  String get langSystem => 'Seguir sistema';

  @override
  String get settingsMiniLyric => 'Sempre mostrar letras no miniplayer';

  @override
  String get settingsKeepRunning =>
      'Continuar em segundo plano ao fechar a janela';

  @override
  String get settingsTrackChangeNotification => 'Notificar ao trocar de faixa';

  @override
  String get trayShowWindow => 'Mostrar janela';

  @override
  String get trayQuit => 'Sair';

  @override
  String get settingsDynamicIsland => 'Ilha Dinâmica';

  @override
  String get settingsDynamicIslandHint =>
      'Mostra o que está tocando ao redor do entalhe superior; passe o mouse para expandir os controles';

  @override
  String get settingsDockArt =>
      'Usar capa do álbum no ícone do Dock ao reproduzir';

  @override
  String aboutDownloadVersion(String version) {
    return 'Baixar $version';
  }

  @override
  String get aboutChecking => 'Verificando…';

  @override
  String get aboutCheckUpdate => 'Verificar atualizações';

  @override
  String get aboutAutoCheck => 'Verificar atualizações automaticamente';

  @override
  String get aboutAnalytics => 'Enviar estatísticas anônimas de uso';

  @override
  String get aboutSourceAndFeedback => 'Código-fonte e feedback';

  @override
  String aboutVersion(String version) {
    return 'Versão $version';
  }

  @override
  String get aboutLogs => 'Arquivos de log';

  @override
  String get aboutLogsHint => 'Anexe ao relatar um problema';

  @override
  String get aboutOpenFolder => 'Abrir pasta';

  @override
  String get aboutOpen => 'Abrir';

  @override
  String updaterNewVersion(String version) {
    return 'Nova versão $version disponível';
  }

  @override
  String get updaterUpToDate => 'Você já está na versão mais recente';

  @override
  String get updaterCheckFailed => 'Falha ao verificar atualizações';

  @override
  String storageClearTitle(String size) {
    return 'Limpar $size de cache?';
  }

  @override
  String get storageClearMessage =>
      'Os caches de API, áudio e imagens serão limpos\ne baixados novamente quando necessário.';

  @override
  String storageCleared(String size) {
    return '$size de cache limpos';
  }

  @override
  String storageLimit(String size) {
    return '/ limite de $size';
  }

  @override
  String storageApi(String size) {
    return 'API $size';
  }

  @override
  String storageAudio(String size) {
    return 'Áudio $size';
  }

  @override
  String storageImage(String size) {
    return 'Imagens $size';
  }

  @override
  String get storageClearing => 'Limpando…';

  @override
  String get storageClearCache => 'Limpar cache';

  @override
  String get storageCacheLimit => 'Limite de cache';

  @override
  String get storageUnlimited => 'Ilimitado';

  @override
  String get storageCategoryImages => 'Cache de imagens';

  @override
  String get storageCategoryAudio => 'Cache de áudio';

  @override
  String get storageCategoryApi => 'Cache de API';

  @override
  String get storageCategoryCoverColors => 'Cache de cores de capa';

  @override
  String get storageCacheFolder => 'Pasta de cache';

  @override
  String get storageChangeFolder => 'Alterar';

  @override
  String get storageFolderChanged => 'Pasta de cache atualizada';

  @override
  String get sourceMusicSource => 'Fonte de música';

  @override
  String get sourceLocal => 'Músicas locais';

  @override
  String get sourceLocalDesc => 'Reproduza arquivos de áudio do seu computador';

  @override
  String get sourceBuiltIn => 'Integrada';

  @override
  String get sourceInUse => 'Em uso';

  @override
  String get sourceScanning => 'Escaneando…';

  @override
  String get sourceNoFolders => 'Nenhuma pasta adicionada';

  @override
  String sourceFolderAlbums(int folders, int albums) {
    return '$folders pastas, $albums álbuns';
  }

  @override
  String get sourceAddFolderEllipsis => 'Adicionar pasta de músicas…';

  @override
  String get sourceAddFolder => 'Adicionar pasta';

  @override
  String get sourceAddMusicFolder => 'Adicionar pasta de músicas';

  @override
  String get sourceRescan => 'Reescanear';

  @override
  String get sourceMusicFolders => 'Pastas de músicas';

  @override
  String get sourceNoFoldersAdded => 'Nenhuma pasta de músicas adicionada';

  @override
  String get sourceOpenInFileManager => 'Abrir no gerenciador de arquivos';

  @override
  String get sourceShowInFileManager => 'Mostrar no gerenciador de arquivos';

  @override
  String get sourceStopScanningFolder => 'Parar de escanear esta pasta';

  @override
  String sourceSwitchedTo(String name) {
    return 'Alternado para \"$name\"';
  }

  @override
  String get sourceFolderAlreadyScanned => 'Esta pasta já está sendo escaneada';

  @override
  String get sourceNoMusicFound => 'Nenhuma música encontrada';

  @override
  String sourceScanningCount(int count) {
    final intl.NumberFormat countNumberFormat =
        intl.NumberFormat.decimalPattern(localeName);
    final String countString = countNumberFormat.format(count);

    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$countString músicas',
      one: '1 música',
    );
    return 'Escaneando… $_temp0';
  }

  @override
  String sourceFoldersUnreadable(int count) {
    final intl.NumberFormat countNumberFormat =
        intl.NumberFormat.decimalPattern(localeName);
    final String countString = countNumberFormat.format(count);

    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$countString pastas não puderam ser lidas e foram ignoradas',
      one: '1 pasta não pôde ser lida e foi ignorada',
    );
    return '$_temp0';
  }

  @override
  String get sourceFolderUnreadable => 'Não pôde ser lida, ignorada';

  @override
  String get sourceCancelScan => 'Cancelar escaneamento';

  @override
  String get sourceNotFound => 'Fonte de música não encontrada';

  @override
  String pluginsLoadedToast(int count) {
    return '$count plugins carregados';
  }

  @override
  String get pluginFind => 'Encontrar plugins';

  @override
  String get pluginInstallTitle => 'Instalar plugin';

  @override
  String get pluginTabInstalled => 'Instalados';

  @override
  String get pluginTabOfficial => 'Oficiais';

  @override
  String get pluginOpenDir => 'Abrir pasta de plugins';

  @override
  String get pluginThirdPartyHint =>
      'Plugins de terceiros são mantidos por seus respectivos autores';

  @override
  String get pluginDevDocs => 'Documentação de plugins ›';

  @override
  String get pluginComingSoon => 'Em breve';

  @override
  String get pluginInstallFromLink => 'Instalar por link';

  @override
  String get pluginInstallFromLinkHint => 'Repositório GitHub, Release ou .zip';

  @override
  String pluginUninstallTitle(String name) {
    return 'Desinstalar \"$name\"?';
  }

  @override
  String get pluginUninstallMessage =>
      'As configurações e os dados de login do plugin serão apagados';

  @override
  String pluginUninstalled(String name) {
    return '\"$name\" desinstalado';
  }

  @override
  String pluginUpdateAvailable(String version) {
    return 'Atualização disponível: $version';
  }

  @override
  String pluginNeedSetting(String field) {
    return 'Requer $field';
  }

  @override
  String pluginSignedInAs(String name) {
    return 'Conectado como $name';
  }

  @override
  String pluginDisabledToast(String name) {
    return '\"$name\" desativado';
  }

  @override
  String pluginEnabledToast(String name) {
    return '\"$name\" ativado';
  }

  @override
  String get pluginHasUpdate => 'Atualizar';

  @override
  String get pluginSignInAccount => 'Entrar';

  @override
  String get pluginSettingsEllipsis => 'Configurações do plugin…';

  @override
  String get pluginDisable => 'Desativar plugin';

  @override
  String get pluginReload => 'Recarregar plugins';

  @override
  String get pluginUninstallEllipsis => 'Desinstalar plugin…';

  @override
  String get pluginDeleteEllipsis => 'Excluir plugin…';

  @override
  String get pluginDisabledBadge => 'Desativado';

  @override
  String get pluginNotLoadedBadge => 'Não carregado';

  @override
  String get pluginNotLoadedStatus => 'Falha ao carregar o plugin';

  @override
  String get pluginEmptyTitle => 'Nenhum plugin instalado';

  @override
  String get pluginEmptyHint => 'Instale via link do GitHub';

  @override
  String get pluginSettingsTitle => 'Configurações do plugin';

  @override
  String get pluginTestConnection => 'Testar conexão';

  @override
  String get pluginTesting => 'Testando…';

  @override
  String get pluginTestOk => 'Conectado';

  @override
  String get pluginSectionAccount => 'Conta';

  @override
  String get pluginSectionCapabilities => 'Recursos';

  @override
  String get pluginSectionPermissions => 'Permissões';

  @override
  String get pluginDisabledHint => 'Plugin desativado. Ative para usar';

  @override
  String get pluginUninstallBtn => 'Desinstalar plugin';

  @override
  String get pluginSignInSyncHint =>
      'Entre para sincronizar favoritos e playlists';

  @override
  String get pluginGetIt => 'Obter ›';

  @override
  String pluginUpdatedToast(String name) {
    return '\"$name\" atualizado';
  }

  @override
  String pluginInstalledToast(String name) {
    return '\"$name\" instalado';
  }

  @override
  String pluginInstallFailed(String error) {
    return 'Falha na instalação: $error';
  }

  @override
  String get pluginInstallPrompt =>
      'Cole o link de um repositório GitHub\nou o link de download do plugin';

  @override
  String get pluginInstallPlaceholder => 'github.com/autor/repositorio';

  @override
  String get pluginInstallSupportHint =>
      'Compatível com repositórios GitHub, Releases, plugin.json e links .zip';

  @override
  String get pluginReading => 'Lendo…';

  @override
  String get pluginNextStep => 'Avançar';

  @override
  String get pluginInstallFromLocal => 'Instalar de pasta local…';

  @override
  String pluginPublishedAgo(String ago) {
    return ', publicado $ago';
  }

  @override
  String get pluginLocalFolder => 'Pasta local';

  @override
  String get pluginLatestCode => 'Código mais recente';

  @override
  String pluginInstalledVersion(String version) {
    return 'Instalado $version';
  }

  @override
  String get pluginPermissionsNeeded => 'Permissões necessárias';

  @override
  String get pluginPermNoNetwork => 'Sem acesso à rede';

  @override
  String get pluginPermNoNetworkDetail => 'Não se conecta a nenhum site';

  @override
  String get pluginPermAnyWebsite => 'Qualquer site';

  @override
  String get pluginPermAnyWebsiteDetail => 'Pode se conectar a qualquer site';

  @override
  String get pluginPermAnyWebsiteFull => 'Pode acessar qualquer site';

  @override
  String get pluginPermNetwork => 'Acesso à rede';

  @override
  String get pluginPermPlayerState => 'Ler estado de reprodução';

  @override
  String get pluginPermPlayerStateDetail =>
      'Pode ver a faixa atual, estado tocar/pausar e progresso';

  @override
  String get pluginPermPlayerLyrics => 'Ler letra atual';

  @override
  String get pluginPermPlayerLyricsDetail =>
      'Pode ver a letra e a tradução da faixa atual';

  @override
  String get pluginPermSignInDetail =>
      'Abre uma página de login e lê os cookies após entrar';

  @override
  String get pluginPermProcess => 'Executar programas locais';

  @override
  String get pluginPermProcessBadge => 'Requer autorização';

  @override
  String pluginPermProcessDetail(String programs) {
    return '$programs. Desativado por padrão; pode ser ativado nas configurações do plugin';
  }

  @override
  String get pluginPermIpc => 'Conectar a apps locais';

  @override
  String pluginPermIpcDetail(String names) {
    return 'Comunica-se com outros apps neste computador: $names';
  }

  @override
  String get pluginPermStorage => 'Armazenamento local';

  @override
  String get pluginPermStorageDetail =>
      'Armazena configurações, estado de login e cache';

  @override
  String get pluginCapabilitiesProvided => 'Recursos oferecidos';

  @override
  String get pluginNavIconHint =>
      'Itens com ícone são adicionados à barra lateral';

  @override
  String get pluginTrustHint => 'Instale apenas plugins de fontes confiáveis';

  @override
  String get pluginInstalling => 'Instalando…';

  @override
  String get pluginYourServer => 'seu servidor configurado';

  @override
  String pluginCanAccessHosts(String hosts) {
    return 'Acessa $hosts';
  }

  @override
  String pluginCanAccessHostsMore(String hosts, int count) {
    return 'Acessa $hosts e $count no total';
  }

  @override
  String get pluginOnlyYourServer => 'Acessa apenas o servidor configurado';

  @override
  String pluginAndYourServer(String hosts) {
    return '$hosts e o servidor configurado';
  }

  @override
  String get pluginAnyProgram => 'Qualquer programa local';

  @override
  String get officialJellyfinDesc => 'Conecte-se a um servidor Jellyfin';

  @override
  String get officialPlexDesc => 'Conecte-se ao Plex Media Server';

  @override
  String get officialSubsonicDesc =>
      'Conecte-se ao Navidrome e outros servidores Subsonic';

  @override
  String get officialEmbyDesc => 'Conecte-se a um servidor Emby';

  @override
  String get officialLastfmDesc => 'Registre o que você ouve no Last.fm';

  @override
  String get officialListenbrainzDesc =>
      'Faça scrobble para o ListenBrainz ou servidor próprio';

  @override
  String get officialDiscordDesc => 'Mostre o que você está ouvindo no Discord';

  @override
  String get officialWebdavDesc =>
      'Reproduza músicas de servidores WebDAV como NAS, Nextcloud ou OpenList';

  @override
  String get capSuggest => 'Sugestões';

  @override
  String get capLyrics => 'Letras';

  @override
  String get capPlaylist => 'Playlists';

  @override
  String get capEditPlaylist => 'Editar playlists';

  @override
  String get capFavorites => 'Favoritos';

  @override
  String get capAlbum => 'Álbuns';

  @override
  String get capArtist => 'Artistas';

  @override
  String get capRadio => 'Rádio';

  @override
  String get capSimilar => 'Semelhantes';

  @override
  String get capHistory => 'Histórico';

  @override
  String get capScrobble => 'Scrobbling';

  @override
  String get capPlaybackStatus => 'Status de reprodução';

  @override
  String get capDislike => 'Não gostei';

  @override
  String get capTrackMenu => 'Menu da faixa';

  @override
  String get mcpPortRangeError => 'A porta deve estar entre 1024 e 65535';

  @override
  String mcpPortUpdated(int port) {
    return 'Porta atualizada para $port';
  }

  @override
  String mcpCopiedLabel(String label) {
    return '$label copiada';
  }

  @override
  String mcpRunning(String url) {
    return 'Em execução · $url';
  }

  @override
  String get mcpStopped => 'Parado';

  @override
  String get mcpEnableLocal => 'Ativar servidor MCP local';

  @override
  String get mcpEnableHint =>
      'Escuta apenas em 127.0.0.1 para clientes de IA externos controlarem reprodução e busca';

  @override
  String mcpSessions(int count) {
    return '$count sessões';
  }

  @override
  String get mcpListenPort => 'Porta';

  @override
  String get mcpPortHint => 'Padrão 18888 (Streamable HTTP)';

  @override
  String get mcpLazyMode => 'Modo de carregamento sob demanda MCP';

  @override
  String mcpLazyHintOn(int core, int lazy) {
    return 'Expõe inicialmente $core ferramentas principais + $lazy ferramentas estendidas sob demanda';
  }

  @override
  String mcpLazyHintOff(int total) {
    return 'Expõe todas as $total ferramentas compatíveis com a fonte atual';
  }

  @override
  String get mcpReadOnly => 'Modo seguro somente leitura';

  @override
  String get mcpReadOnlyHint =>
      'Bloqueia ações de escrita como editar playlists, comentar e curtir';

  @override
  String get mcpAuthSection => 'Autenticação';

  @override
  String get mcpRequireToken => 'Exigir Bearer Token';

  @override
  String get mcpRequireTokenHint =>
      'Os clientes devem enviar o cabeçalho Authorization: Bearer <token>';

  @override
  String get mcpHttpConfigTitle => 'Configuração do cliente (Streamable HTTP)';

  @override
  String get mcpHttpConfigDesc =>
      'Para clientes HTTP MCP como Antigravity, Cursor e Claude:';

  @override
  String get mcpCopyHttpConfig => 'Copiar config. HTTP';

  @override
  String get mcpHttpConfigLabel => 'Configuração Streamable HTTP';

  @override
  String get mcpStdioConfigTitle =>
      'Configuração de ponte Stdio (despertar automático)';

  @override
  String get mcpStdioConfigDesc =>
      'Para clientes apenas stdio; inicia o app em segundo plano automaticamente se não estiver aberto:';

  @override
  String get mcpCopyStdioConfig => 'Copiar config. Stdio';

  @override
  String get mcpStdioConfigLabel => 'Configuração de ponte Stdio';

  @override
  String mcpPortStartFailed(int port, String error) {
    return 'Falha ao iniciar na porta $port: $error';
  }

  @override
  String get tabSongs => 'Músicas';

  @override
  String get tabAlbums => 'Álbuns';

  @override
  String get tabPlaylists => 'Playlists';

  @override
  String get tabArtists => 'Artistas';

  @override
  String get tabArtistSearch => 'Artistas';

  @override
  String get sortTitleAZ => 'Título A-Z';

  @override
  String get sortTitleZA => 'Título Z-A';

  @override
  String get sortReleaseDate => 'Data de lançamento';

  @override
  String get sortDefault => 'Padrão';

  @override
  String get sortAddedTime => 'Data de adição';

  @override
  String get sortArtistAZ => 'Artista A-Z';

  @override
  String get sortArtistZA => 'Artista Z-A';

  @override
  String get sortAlbumAZ => 'Álbum A-Z';

  @override
  String get sortAlbumZA => 'Álbum Z-A';

  @override
  String get libraryEmptyTitle => 'Sua biblioteca está vazia';

  @override
  String get libraryAddSource => 'Adicionar fonte de música';

  @override
  String get libraryNoAlbums => 'Nenhum álbum ainda';

  @override
  String get libraryNoSongs => 'Nenhuma música ainda';

  @override
  String get libraryNoPlaylists => 'Nenhuma playlist ainda';

  @override
  String get libraryNoArtists => 'Nenhum artista ainda';

  @override
  String get libraryEarlier => 'Anteriores';

  @override
  String get libraryCreatedByMe => 'Criadas por mim';

  @override
  String get libraryCollected => 'Salvas';

  @override
  String countTracks(int count) {
    return '$count faixas';
  }

  @override
  String countSongs(int count) {
    return '$count músicas';
  }

  @override
  String countAlbums(int count) {
    return '$count álbuns';
  }

  @override
  String countPlays(String count) {
    return '$count reproduções';
  }

  @override
  String countComments(String count) {
    return '$count comentários';
  }

  @override
  String durationHours(int count) {
    return '$count h';
  }

  @override
  String durationMinutes(int count) {
    return '$count min';
  }

  @override
  String albumTracksDuration(int tracks, int minutes) {
    return '$tracks faixas · $minutes min';
  }

  @override
  String get albumNotFound => 'Álbum não encontrado';

  @override
  String get albumKindAlbum => 'Álbum';

  @override
  String get albumKindSingle => 'Single';

  @override
  String get albumKindCompilation => 'Coletânea';

  @override
  String get albumTracksTitle => 'Faixas';

  @override
  String albumReleasedIn(int year) {
    return 'Lançado em $year';
  }

  @override
  String albumReleasedOn(String date) {
    return 'Lançado em $date';
  }

  @override
  String artistFollowed(String name) {
    return 'Seguindo $name';
  }

  @override
  String get artistUnfollowed => 'Deixou de seguir';

  @override
  String get artistFollowFailed =>
      'Não foi possível seguir, tente novamente mais tarde';

  @override
  String get artistUnfollowFailed =>
      'Não foi possível deixar de seguir, tente novamente mais tarde';

  @override
  String get artistSimilar => 'Artistas semelhantes';

  @override
  String artistHotTracksOf(String name) {
    return 'Populares de $name';
  }

  @override
  String get artistLatestRelease => 'Último lançamento';

  @override
  String get artistHotTracks => 'Populares';

  @override
  String get artistSinglesAndEps => 'Singles e EPs';

  @override
  String get playlistSearchPlaceholder => 'Buscar na playlist';

  @override
  String playlistDeleteConfirmTitle(String name) {
    return 'Excluir \"$name\"?';
  }

  @override
  String get playlistDeleteConfirmMessage =>
      'Esta playlist será excluída permanentemente.';

  @override
  String get playlistColTitle => 'Título';

  @override
  String get playlistColAlbum => 'Álbum';

  @override
  String get playlistColAdded => 'Adicionada em';

  @override
  String get playlistEmpty => 'Nenhuma faixa nesta playlist';

  @override
  String playlistNoMatch(String query) {
    return 'Nenhum resultado para \"$query\"';
  }

  @override
  String playlistTagCount(String tag, int count) {
    return '\"$tag\" tem $count faixas';
  }

  @override
  String get searchPlaceholder =>
      'Buscar músicas, álbuns, artistas e playlists';

  @override
  String get searchSuggestions => 'Sugestões de busca';

  @override
  String get searchUnsupported => 'Este plugin não oferece suporte à busca.';

  @override
  String get searchRecent => 'Buscas recentes';

  @override
  String get searchRecentResults => 'Resultados recentes';

  @override
  String get searchHot => 'Em alta';

  @override
  String get searchRemoveHistory => 'Remover do histórico';

  @override
  String get searchNoSongs => 'Nenhuma música encontrada';

  @override
  String get searchNoAlbums => 'Nenhum álbum encontrado';

  @override
  String get searchNoArtists => 'Nenhum artista encontrado';

  @override
  String get searchNoPlaylists => 'Nenhuma playlist encontrada';

  @override
  String searchNoResults(String query) {
    return 'Nenhum resultado para \"$query\"';
  }

  @override
  String searchViewAllSongs(int count) {
    return 'Ver todas as $count músicas';
  }

  @override
  String searchViewAllAlbums(int count) {
    return 'Ver todos os $count álbuns';
  }

  @override
  String searchAllCount(int count) {
    return 'Todos ($count)';
  }

  @override
  String searchQueueName(String query) {
    return 'Busca \"$query\"';
  }

  @override
  String searchMcpQueueName(String query) {
    return 'Busca: $query';
  }

  @override
  String get commentSortHot => 'Populares';

  @override
  String get commentSortLatest => 'Recentes';

  @override
  String get commentWrite => 'Escrever comentário';

  @override
  String get commentEmpty => 'Nenhum comentário ainda';

  @override
  String get commentLoadFailed => 'Falha ao carregar comentários';

  @override
  String get commentLikeFailed => 'Falha ao curtir';

  @override
  String get commentAnonymous => 'Anônimo';

  @override
  String get commentReply => 'Responder';

  @override
  String get commentPosted => 'Comentário publicado';

  @override
  String get commentReplyPosted => 'Resposta publicada';

  @override
  String get commentPostFailed => 'Falha ao publicar';

  @override
  String get commentWriteTo => 'Comentar em';

  @override
  String get commentPosting => 'Publicando…';

  @override
  String get commentPost => 'Publicar';

  @override
  String get commentPlaceholder => 'Escreva um comentário…';

  @override
  String commentReplyPlaceholder(String name) {
    return 'Responder a $name…';
  }

  @override
  String get profileLocalUnsupported =>
      'Músicas locais não possuem página de perfil.';

  @override
  String profileSourceUnsupported(String name) {
    return '\"$name\" não possui página de perfil.';
  }

  @override
  String profileSignInHint(String name) {
    return 'Entre em \"$name\" para ver seu perfil.';
  }

  @override
  String get profileTopArtists => 'Artistas mais ouvidos';

  @override
  String get profileMostPlayed => 'Mais ouvidas';

  @override
  String get profileMyPlaylists => 'Minhas playlists';

  @override
  String signOutConfirmTitle(String name) {
    return 'Sair de \"$name\"?';
  }

  @override
  String get signOutConfirmMessage =>
      'Sua biblioteca, playlists e recomendações desta fonte ficarão ocultas\naté você entrar novamente.';

  @override
  String signInDialogTitle(String name) {
    return 'Entrar em $name';
  }

  @override
  String pluginUiFrom(String name) {
    return 'De $name';
  }

  @override
  String get signInQrFailed => 'Falha ao gerar código QR';

  @override
  String get remoteNeedSignIn => 'É necessário entrar';

  @override
  String remoteErrorKind(String kind) {
    return 'Erro ($kind)';
  }

  @override
  String remotePluginMissing(String id) {
    return 'O plugin $id não está carregado. Recarregue os plugins nas Configurações.';
  }

  @override
  String get remoteSwitchToLocalHint =>
      'Você pode voltar para Músicas locais nas Configurações';

  @override
  String get remoteNoDiscover =>
      'Este plugin não tem página Explorar. Tente usar a Busca.';

  @override
  String get remoteNoHome =>
      'Este plugin não tem página inicial. Tente usar a Busca.';

  @override
  String get remoteNoContent => 'Nada por aqui ainda.';

  @override
  String get remotePlayAlbumFailed =>
      'Não foi possível tocar este álbum, tente novamente mais tarde';

  @override
  String get greetingLateNight => 'Boa madrugada';

  @override
  String get greetingMorning => 'Bom dia';

  @override
  String get greetingNoon => 'Boa tarde';

  @override
  String get greetingAfternoon => 'Boa tarde';

  @override
  String get greetingEvening => 'Boa noite';

  @override
  String get localRecentlyAdded => 'Adicionadas recentemente';

  @override
  String get localEmptyHint =>
      'Nenhuma música ainda. Adicione uma pasta de músicas nas Configurações';

  @override
  String get localArtistNotFound => 'Artista não encontrado';

  @override
  String get localFileMovedOrDeleted => 'Arquivo movido ou excluído';

  @override
  String get timeJustNow => 'Agora mesmo';

  @override
  String timeMinutesAgo(int count) {
    return 'há $count min';
  }

  @override
  String timeHoursAgo(int count) {
    return 'há $count h';
  }

  @override
  String timeDaysAgo(int count) {
    return 'há $count d';
  }

  @override
  String timeMonthsAgo(int count) {
    return 'há $count meses';
  }

  @override
  String timeYearsAgo(int count) {
    return 'há $count anos';
  }

  @override
  String get timeToday => 'Hoje';

  @override
  String get timeYesterday => 'Ontem';

  @override
  String dateYear(int year) {
    return '$year';
  }

  @override
  String dateYearMonth(int year, int month) {
    return '$month/$year';
  }

  @override
  String dateMonthDay(int month, int day) {
    return '$day/$month';
  }

  @override
  String dateYearMonthDay(int year, int month, int day) {
    return '$day/$month/$year';
  }

  @override
  String toastSignedInAs(String name) {
    return 'Conectado: $name';
  }

  @override
  String get toastNotSignedIn => 'Não conectado';

  @override
  String get toastSignOutFailed => 'Falha ao sair';

  @override
  String get toastPlayAlbumFailed => 'Não foi possível tocar este álbum';

  @override
  String get toastPlayPlaylistFailed => 'Não foi possível tocar esta playlist';

  @override
  String toastPlaybackError(String error) {
    return 'Erro de reprodução: $error';
  }

  @override
  String toastCannotPlayTrack(String title) {
    return 'Não é possível tocar \"$title\"';
  }

  @override
  String toastStationEmpty(String name) {
    return 'Nenhuma faixa em $name';
  }

  @override
  String toastStationOpenFailed(String name) {
    return 'Não foi possível abrir $name';
  }

  @override
  String toastAddedToPlaylist(String name) {
    return 'Adicionada a \"$name\"';
  }

  @override
  String toastAddToPlaylistFailed(String name) {
    return 'Não foi possível adicionar a \"$name\"';
  }

  @override
  String toastPlaylistCreated(String name) {
    return 'Playlist \"$name\" criada';
  }

  @override
  String get toastCreatePlaylistFailed => 'Não foi possível criar a playlist';

  @override
  String get toastRemovedFromPlaylist => 'Removida da playlist';

  @override
  String get toastRemoveFromPlaylistFailed =>
      'Não foi possível remover da playlist';

  @override
  String toastPlaylistRenamed(String name) {
    return 'Renomeada para \"$name\"';
  }

  @override
  String get toastRenamePlaylistFailed =>
      'Não foi possível renomear a playlist';

  @override
  String toastPlaylistDeleted(String name) {
    return '\"$name\" excluída';
  }

  @override
  String get toastDeletePlaylistFailed => 'Não foi possível excluir a playlist';

  @override
  String get toastMovePlaylistTrackFailed =>
      'Não foi possível reordenar as faixas';

  @override
  String get toastNoSimilarFound => 'Nenhuma música semelhante encontrada';

  @override
  String toastSimilarQueueName(String title) {
    return 'Semelhantes a \"$title\"';
  }

  @override
  String get toastFindSimilarFailed =>
      'Não foi possível encontrar músicas semelhantes';

  @override
  String toastActionFailed(String title) {
    return '\"$title\" falhou';
  }

  @override
  String get toastDisliked => 'Recomendaremos menos músicas assim';

  @override
  String toastDislikeFailed(String name) {
    return 'Não foi possível notificar $name';
  }

  @override
  String get toastLikeFailed => 'Não foi possível curtir esta faixa';

  @override
  String get toastUnlikeFailed => 'Não foi possível descurtir esta faixa';

  @override
  String get toastSaveAlbumFailed => 'Não foi possível salvar este álbum';

  @override
  String get toastUnsaveAlbumFailed => 'Não foi possível remover este álbum';

  @override
  String toastAlbumSaved(String title) {
    return '\"$title\" salvo';
  }

  @override
  String get toastAlbumUnsaved => 'Removido da biblioteca';

  @override
  String get toastSavePlaylistFailed => 'Não foi possível salvar esta playlist';

  @override
  String get toastUnsavePlaylistFailed =>
      'Não foi possível remover esta playlist';

  @override
  String toastPlaylistSaved(String title) {
    return '\"$title\" salva';
  }

  @override
  String get toastPlaylistUnsaved => 'Removida da biblioteca';

  @override
  String pluginErrIdTaken(String id) {
    return 'id $id já está em uso';
  }

  @override
  String pluginErrMinAppVersion(String required, String current) {
    return 'Requer YesPlayMusic $required ou superior (atual: $current)';
  }

  @override
  String get pluginErrEmptyLink => 'Insira um link';

  @override
  String get pluginErrInvalidLink => 'Link não reconhecido';

  @override
  String pluginErrDownloadNetwork(String error) {
    return 'Falha no download, verifique sua rede: $error';
  }

  @override
  String pluginErrRepoNotFound(String slug) {
    return 'Repositório GitHub $slug não encontrado';
  }

  @override
  String pluginErrNoManifestInPath(String path) {
    return 'plugin.json não encontrado em $path';
  }

  @override
  String get pluginErrNoManifestInLink =>
      'plugin.json não encontrado neste link';

  @override
  String pluginErrMissingEntry(String file) {
    return 'O plugin não tem o arquivo de entrada $file';
  }

  @override
  String pluginErrNotFoundUrl(String url) {
    return 'Não encontrado: $url';
  }

  @override
  String get pluginErrGithubRateLimit =>
      'O GitHub recusou a solicitação temporariamente (limite de taxa). Tente novamente mais tarde';

  @override
  String pluginErrDownloadHttp(int code) {
    return 'Falha no download: HTTP $code';
  }

  @override
  String get pluginErrTooLarge => 'O plugin é muito grande (excede 50 MB)';

  @override
  String get pluginErrInvalidZip => 'O arquivo baixado não é um .zip válido';

  @override
  String pluginErrManifestJson(String error) {
    return 'plugin.json não é um JSON válido: $error';
  }

  @override
  String get pluginErrManifestObject => 'plugin.json deve ser um objeto JSON';

  @override
  String pluginErrManifestPlayer(String value) {
    return 'permissions.player contém valor não suportado \"$value\"; apenas \"state\" e \"lyrics\" são suportados';
  }

  @override
  String pluginErrManifestIdChars(String id) {
    return 'id \"$id\" só pode conter letras minúsculas, dígitos e . _ -';
  }

  @override
  String get pluginErrManifestIdLocal => 'id \"local\" é reservado';

  @override
  String get pluginErrManifestNoName => 'Campo name ausente';

  @override
  String pluginErrManifestMain(String file) {
    return 'main \"$file\" deve ser um arquivo .js dentro da pasta do plugin';
  }

  @override
  String pluginErrManifestIcon(String file) {
    return 'icon \"$file\" deve ser um arquivo png, jpg ou webp dentro da pasta do plugin';
  }

  @override
  String pluginErrStopped(String name) {
    return '$name parou';
  }

  @override
  String pluginErrNoManifestDir(String dir) {
    return '$dir: plugin.json ausente';
  }

  @override
  String pluginErrMinVersionSimple(String name, String version) {
    return '$name requer YesPlayMusic $version ou superior';
  }

  @override
  String pluginErrProcessExited(String name) {
    return '$name: o processo do plugin foi encerrado inesperadamente';
  }

  @override
  String pluginErrNotObject(String name, String op) {
    return '$name.$op não retornou um objeto';
  }

  @override
  String pluginErrNotArray(String name, String op) {
    return '$name.$op não retornou uma lista';
  }

  @override
  String pluginErrInvalidStreamUrl(String name) {
    return '$name retornou um endereço de reprodução inválido';
  }

  @override
  String pluginErrDuplicateId(String id) {
    return 'id de plugin duplicado: $id';
  }

  @override
  String pluginErrTimeoutDisabled(int seconds) {
    return 'O plugin não respondeu em ${seconds}s e foi desativado';
  }

  @override
  String get pluginErrOomDisabled =>
      'O plugin ficou sem memória e foi desativado';

  @override
  String get pluginErrLoadTimeout => 'Tempo limite de carregamento excedido';

  @override
  String pluginErrOpTimeout(String op, int seconds) {
    return '$op expirou (${seconds}s)';
  }

  @override
  String get pluginErrClosed => 'Plugin fechado';

  @override
  String sourceErrUnsupported(String name, String op) {
    return '$name não oferece suporte a $op';
  }

  @override
  String sourceErrNotFound(String source) {
    return 'Fonte não encontrada: $source';
  }

  @override
  String get actionReplace => 'Substituir';

  @override
  String pluginIdConflict(String name, String source) {
    return '\"$name\" já está instalado de $source, uma fonte diferente com o mesmo id. Substituí-lo limpará suas configurações, login e permissões concedidas.';
  }

  @override
  String pluginIdConflictUnknown(String name) {
    return '\"$name\" já está instalado com o mesmo id, mas não é possível confirmar se vem da mesma fonte. Substituí-lo limpará suas configurações, login e permissões concedidas.';
  }

  @override
  String get pluginCheckUpdate => 'Verificar atualizações';

  @override
  String pluginUpToDate(String name) {
    return '\"$name\" já está atualizado';
  }

  @override
  String pluginUpdateFoundToast(String name, String version) {
    return '\"$name\" pode ser atualizado para $version';
  }

  @override
  String pluginUpdateCheckFailed(String error) {
    return 'Não foi possível verificar atualizações: $error';
  }

  @override
  String get pluginSectionUpdates => 'Atualizações';

  @override
  String get pluginAutoUpdate => 'Atualizar automaticamente';

  @override
  String get pluginAutoUpdateDetail =>
      'Instala novas versões em segundo plano. Versões que pedirem novas permissões ainda exigirão sua confirmação.';

  @override
  String get pluginAutoUpdateUnsupported =>
      'Disponível apenas para plugins instalados do GitHub ou com repositório GitHub declarado em plugin.json.';

  @override
  String pluginAutoUpdatedToast(String name, String version) {
    return '\"$name\" atualizado para $version';
  }

  @override
  String get settingsReplayGain => 'Normalização de volume';

  @override
  String get settingsReplayGainHint => 'Mantém todas as faixas no mesmo volume';

  @override
  String get gainModeOff => 'Desativada';

  @override
  String get gainModeTrack => 'Por faixa';

  @override
  String get gainModeAlbum => 'Por álbum';

  @override
  String get gainModeSmart => 'Inteligente';

  @override
  String get gainModeOffInfo => 'As faixas tocam no volume original.';

  @override
  String get gainModeTrackInfo =>
      'Cada faixa é ajustada para um volume semelhante. Ideal para modo aleatório ou playlists com faixas de álbuns diferentes.';

  @override
  String get gainModeAlbumInfo =>
      'O álbum inteiro é ajustado em conjunto, preservando a dinâmica entre as faixas. Ideal para ouvir álbuns completos.';

  @override
  String get gainModeSmartInfo =>
      'Usa Por álbum ao ouvir um álbum em ordem e Por faixa nos demais casos (aleatório, playlists, rádio).';

  @override
  String get gainModeNote =>
      'Requer tags ReplayGain no arquivo ou informações de volume do plugin. Faixas sem esses dados não são ajustadas.';

  @override
  String get settingsEqualizer => 'Equalizador';

  @override
  String get eqPresetFlat => 'Plano';

  @override
  String get eqPresetPop => 'Pop';

  @override
  String get eqPresetRock => 'Rock';

  @override
  String get eqPresetVocal => 'Vocal';

  @override
  String get eqPresetBassBoost => 'Reforço de graves';

  @override
  String get eqPresetTrebleBoost => 'Reforço de agudos';

  @override
  String get eqPresetClassical => 'Clássica';

  @override
  String get eqPresetJazz => 'Jazz';

  @override
  String get eqPresetElectronic => 'Eletrônica';

  @override
  String get eqPresetCustom => 'Personalizado';

  @override
  String get sleepTimer => 'Timer de sono';

  @override
  String sleepMinutes(int n) {
    return '$n min';
  }

  @override
  String get sleepCustom => 'Personalizado…';

  @override
  String get sleepAfterTrack => 'Fim desta faixa';

  @override
  String get sleepOff => 'Desativar timer';

  @override
  String sleepLeft(String time) {
    return 'Restam $time';
  }

  @override
  String get sleepCustomTitle => 'Parar reprodução após';

  @override
  String get sleepCustomPlaceholder => 'Minutos';

  @override
  String get sleepCustomAction => 'Iniciar';

  @override
  String toastSleepIn(int n) {
    return 'A reprodução será interrompida em $n min';
  }

  @override
  String get toastSleepAfterTrack =>
      'A reprodução será interrompida após esta faixa';

  @override
  String get toastSleepOff => 'Timer de sono desativado';

  @override
  String get shortcutEnableGlobal => 'Ativar atalhos globais';

  @override
  String get shortcutResetDefaults => 'Restaurar padrões';

  @override
  String get shortcutColumnAction => 'Ação';

  @override
  String get shortcutScopeApp => 'No app';

  @override
  String get shortcutScopeGlobal => 'Global';

  @override
  String get shortcutUnset => 'Não definido';

  @override
  String get shortcutOpenSearch => 'Abrir busca';

  @override
  String get shortcutModifiers => 'Modificadores';

  @override
  String get shortcutMainKey => 'Tecla';

  @override
  String get shortcutMoreKeys => 'Mais teclas';

  @override
  String get shortcutCommonKeys => 'Teclas comuns';

  @override
  String get shortcutClear => 'Limpar';

  @override
  String get shortcutReplace => 'Substituir';

  @override
  String shortcutConflictUsedBy(String action) {
    return 'Usado por \"$action\"';
  }

  @override
  String get pluginInstallFromZip => 'Instalar de .zip…';

  @override
  String get pluginLocalZip => '.zip local';

  @override
  String get pluginSyncLocal => 'Sincronizar da pasta local';

  @override
  String get actionSync => 'Sincronizar';

  @override
  String get pluginSyncing => 'Sincronizando…';

  @override
  String pluginSyncedToast(String name) {
    return '\"$name\" sincronizado';
  }

  @override
  String get pluginLocalSourceMissingTitle => 'Pasta local não encontrada';

  @override
  String get pluginLocalSourceMissingMessage =>
      'A pasta original foi movida ou não pode ser acessada. Escolha uma nova pasta para sincronizar.';

  @override
  String get pluginChooseFolder => 'Escolher pasta';

  @override
  String get pluginErrSyncSymlink =>
      'Plugins em link simbólico não precisam ser sobrescritos; recarregue os plugins';

  @override
  String get pluginErrSyncOverlap =>
      'A pasta de origem sobrepõe a pasta do plugin instalado';

  @override
  String pluginErrSyncIdMismatch(String expected, String actual) {
    return 'A pasta contém o plugin \"$actual\", esperado \"$expected\"';
  }

  @override
  String get pluginDiagnostics => 'Diagnóstico';

  @override
  String get pluginDiagnosticsEmpty => 'Nenhum registro de diagnóstico';

  @override
  String get pluginDiagnosticsEmptySub =>
      'Saídas do console, eventos de ciclo de vida e resultados de chamadas desta sessão aparecerão aqui';

  @override
  String get pluginDiagnosticsKindConsole => 'Console';

  @override
  String get pluginDiagnosticsKindLifecycle => 'Ciclo de vida';

  @override
  String get pluginDiagnosticsKindCall => 'Chamada';

  @override
  String get pluginDiagnosticsOk => 'Sucesso';

  @override
  String get pluginDiagnosticsFailed => 'Falhou';
}
