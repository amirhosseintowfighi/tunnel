// rea decompile_all
// name: main.(*Router).Send
// address: 0x6db220
// body: available
// range: 0x6db220-0x6db40b inclusive
// range: 0x6db42a-0x6dc14c inclusive
// non_contiguous: true
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main___Router__Send(main_Router *r,context_Context ctx,int lane,io_Writer output,
                        func___error **flush,error ~r0)

{
  sdword *psVar1;
  sdword sVar2;
  code *pcVar3;
  internal_runtime_maps_Map *piVar4;
  main_flowQueue *q;
  undefined1 uVar5;
  undefined8 extraout_RAX;
  undefined8 *extraout_RAX_00;
  undefined8 *extraout_RAX_01;
  undefined8 *puVar6;
  undefined8 extraout_RAX_02;
  undefined8 extraout_RAX_03;
  undefined8 extraout_RAX_04;
  undefined8 uVar7;
  undefined8 *extraout_RAX_05;
  undefined8 *extraout_RAX_06;
  undefined8 *extraout_RAX_07;
  int iVar8;
  int extraout_RAX_08;
  void *extraout_RAX_09;
  void *extraout_RAX_10;
  uint extraout_RAX_11;
  int extraout_RAX_12;
  undefined8 extraout_RAX_13;
  undefined8 extraout_RAX_14;
  undefined8 extraout_RAX_15;
  uint extraout_RAX_16;
  undefined8 extraout_RAX_17;
  undefined8 extraout_RAX_18;
  undefined8 extraout_RAX_19;
  undefined8 extraout_RAX_20;
  main_Router *extraout_RAX_21;
  undefined8 extraout_RCX;
  undefined8 uVar9;
  int iVar10;
  uint uVar11;
  uint extraout_RCX_00;
  uint extraout_RCX_01;
  undefined8 extraout_RCX_02;
  undefined8 extraout_RCX_03;
  undefined8 extraout_RCX_04;
  void *pvVar12;
  undefined8 extraout_RCX_05;
  func___error **extraout_RCX_06;
  uint newLen;
  undefined8 extraout_RBX;
  int extraout_RBX_00;
  uint extraout_RBX_01;
  uint extraout_RBX_02;
  int extraout_RBX_03;
  undefined8 extraout_RBX_04;
  undefined8 extraout_RBX_05;
  undefined8 extraout_RBX_06;
  int extraout_RBX_07;
  undefined8 extraout_RBX_08;
  undefined8 extraout_RBX_09;
  int extraout_RBX_10;
  undefined1 *puVar13;
  undefined1 *unaff_RBP;
  undefined1 *puVar14;
  undefined8 in_RSI;
  undefined8 extraout_RSI;
  internal_sync_Mutex *m;
  int iVar15;
  int extraout_RSI_00;
  int extraout_RSI_01;
  internal_abi_ITab *piVar16;
  undefined8 extraout_RSI_02;
  char extraout_DIL;
  int in_RDI;
  int extraout_RDI;
  void *~r0_00;
  void *~r0_01;
  undefined8 extraout_RDI_00;
  undefined8 extraout_RDI_01;
  int extraout_RDI_02;
  undefined8 in_R8;
  uint newLen_00;
  undefined8 extraout_R8;
  undefined8 in_R9;
  int iVar17;
  undefined8 extraout_R9;
  bool ~r1;
  undefined8 *extraout_R11;
  undefined8 *extraout_R11_00;
  undefined8 *extraout_R11_01;
  int unaff_R14;
  bool bVar18;
  double dVar19;
  undefined8 in_XMM15_Qa;
  undefined8 in_XMM15_Qb;
  undefined1 auVar20 [16];
  uintptr writeErr_itab;
  int packet_len;
  uintptr laneContext_itab;
  uintptr err_itab;
  int data_len;
  int data_cap;
  uint64 before [3];
  error ~r0_local;
  uint8 *writeErr_data;
  uint8 *packet_ptr;
  uint8 *laneContext_data;
  uint8 *err_data;
  uint8 *data_ptr;
  
                    /* Unresolved local var: uint64 generation@[???]
                       Unresolved local var: func() * * interrupt@[???]
                       Unresolved local var: func()_bool * * stop@[???]
                       Unresolved local var: func()_bool * * stopRouter@[???]
                       Unresolved local var: context.Context laneContext@[???]
                       Unresolved local var: error err@[???]
                       Unresolved local var: []uint8 data@[???] */
  while (puVar13 = (undefined1 *)register0x00000020, puVar14 = unaff_RBP,
        (undefined1 *)((int)register0x00000020 + -0x228) <= *(undefined1 **)(unaff_R14 + 0x10)) {
LAB_006dc0f8:
    *(main_Router **)(puVar13 + 8) = r;
    *(int *)(puVar13 + 0x10) = lane;
    *(func___error ***)(puVar13 + 0x18) = flush;
    *(int *)(puVar13 + 0x20) = in_RDI;
    *(undefined8 *)(puVar13 + 0x28) = in_RSI;
    *(undefined8 *)(puVar13 + 0x30) = in_R8;
    *(undefined8 *)(puVar13 + 0x38) = in_R9;
    *(undefined8 *)(puVar13 + -8) = 0x6dc125;
    runtime_morestack_noctxt();
    r = *(main_Router **)(puVar13 + 8);
    lane = *(int *)(puVar13 + 0x10);
    flush = *(func___error ***)(puVar13 + 0x18);
    in_RDI = *(int *)(puVar13 + 0x20);
    in_RSI = *(undefined8 *)(puVar13 + 0x28);
    in_R8 = *(undefined8 *)(puVar13 + 0x30);
    in_R9 = *(undefined8 *)(puVar13 + 0x38);
    register0x00000020 = (BADSPACEBASE *)puVar13;
    unaff_RBP = puVar14;
  }
  puVar14 = (undefined1 *)((int)register0x00000020 + -8);
  *(undefined1 **)((int)register0x00000020 + -8) = unaff_RBP;
  *(main_Router **)((int)register0x00000020 + 8) = r;
  *(int *)((int)register0x00000020 + 0x20) = in_RDI;
  *(undefined8 *)((int)register0x00000020 + 0x38) = in_R9;
  *(undefined8 *)((int)register0x00000020 + 0x30) = in_R8;
  *(undefined8 *)((int)register0x00000020 + 0x28) = in_RSI;
  *(func___error ***)((int)register0x00000020 + 0x18) = flush;
  *(int *)((int)register0x00000020 + 0x10) = lane;
  *(undefined8 *)((int)register0x00000020 + -0xe8) = in_XMM15_Qa;
  *(undefined8 *)((int)register0x00000020 + -0xe0) = in_XMM15_Qb;
  *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6db288;
  main___Router__begin
            (r,in_RDI,false,in_RDI,*(context_Context *)((int)register0x00000020 + -0x2a8),
             *(error *)((int)register0x00000020 + -0x298));
  if (extraout_RDI != 0) {
    *(int *)((int)register0x00000020 + -0xe8) = extraout_RDI;
    *(undefined8 *)((int)register0x00000020 + -0xe0) = extraout_RSI;
    *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6db43f;
    runtime_deferreturn();
    return;
  }
  *(undefined8 *)((int)register0x00000020 + -0x1f0) = extraout_RAX;
  *(undefined8 *)((int)register0x00000020 + -0xc0) = extraout_RCX;
  *(undefined8 *)((int)register0x00000020 + -0x1f8) = extraout_RBX;
  *(code **)((int)register0x00000020 + -0x20) = main___Router__Send_deferwrap1;
  *(undefined8 *)((int)register0x00000020 + -0x18) = *(undefined8 *)((int)register0x00000020 + 8);
  *(undefined8 *)((int)register0x00000020 + -0x10) = *(undefined8 *)((int)register0x00000020 + 0x20)
  ;
  *(undefined1 **)((int)register0x00000020 + -0x100) =
       (undefined1 *)((int)register0x00000020 + -0x20);
  *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6db2f5;
  runtime_deferprocStack((runtime__defer *)((int)register0x00000020 + -0x118));
  *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6db30b;
  runtime_mallocgcSmallScanNoHeaderSC3(0x18,(internal_abi_Type *)&DAT_00a99f98,true,~r0_00);
  *extraout_RAX_00 = main___Router__Send_func1;
  extraout_RAX_00[1] = *(undefined8 *)((int)register0x00000020 + 0x28);
  if (runtime_writeBarrier._0_4_ == 0) {
    uVar9 = *(undefined8 *)((int)register0x00000020 + 0x30);
    puVar6 = extraout_RAX_00;
  }
  else {
    *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6db339;
    runtime_gcWriteBarrier1();
    uVar9 = *(undefined8 *)((int)register0x00000020 + 0x30);
    *extraout_R11 = uVar9;
    puVar6 = extraout_RAX_01;
  }
  *(undefined8 **)((int)register0x00000020 + -0x88) = puVar6;
  puVar6[2] = uVar9;
  *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6db368;
  context_AfterFunc(*(context_Context *)((int)register0x00000020 + -0x2a8),
                    *(func__ ***)((int)register0x00000020 + 0x10),
                    *(func___bool ***)((int)register0x00000020 + 0x18));
  *(code **)((int)register0x00000020 + -0x30) = main___Router__Send_deferwrap2;
  *(undefined8 *)((int)register0x00000020 + -0x28) = extraout_RAX_02;
  *(undefined1 **)((int)register0x00000020 + -0x130) =
       (undefined1 *)((int)register0x00000020 + -0x30);
  *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6db39c;
  runtime_deferprocStack((runtime__defer *)((int)register0x00000020 + -0x148));
  *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6db3b9;
  context_AfterFunc(*(context_Context *)((int)register0x00000020 + -0x2a8),
                    *(func__ ***)((int)register0x00000020 + -0x1f8),
                    *(func___bool ***)((int)register0x00000020 + -0xc0));
  *(code **)((int)register0x00000020 + -0x40) = main___Router__Send_deferwrap3;
  *(undefined8 *)((int)register0x00000020 + -0x38) = extraout_RAX_03;
  *(undefined1 **)((int)register0x00000020 + -0x160) =
       (undefined1 *)((int)register0x00000020 + -0x40);
  *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6db3ed;
  runtime_deferprocStack((runtime__defer *)((int)register0x00000020 + -0x178));
  *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6db405;
  runtime_makeslice((internal_abi_Type *)&DAT_00a8a798,0,0x10000,~r0_01);
  puVar13 = (undefined1 *)((int)register0x00000020 + -0x2a8);
  uVar9 = 0x10000;
  uVar7 = extraout_RAX_04;
LAB_006db468:
  *(undefined8 *)((int)register0x00000020 + -0xb0) = uVar7;
  *(undefined8 *)((int)register0x00000020 + -0x1d0) = uVar9;
                    /* Unresolved local var: int bound@[???]
                       Unresolved local var: time.Duration flushTime@[???]
                       Unresolved local var: int n@[???]
                       Unresolved local var: time.Duration writeTime@[???]
                       Unresolved local var: bool pending@[???]
                       Unresolved local var: error writeErr@[???]
                       Unresolved local var: error err@[???] */
  pcVar3 = *(code **)(*(int *)((int)register0x00000020 + 0x10) + 0x28);
  *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6db48e;
  auVar20 = (*pcVar3)(*(undefined8 *)((int)register0x00000020 + 0x18));
  if (auVar20._0_8_ != 0) {
    *(undefined1 (*) [16])((int)register0x00000020 + -0xe8) = auVar20;
    *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6dbf93;
    runtime_deferreturn();
    return;
  }
  iVar15 = *(int *)((int)register0x00000020 + 8);
  m = (internal_sync_Mutex *)(iVar15 + 0x40);
  *(internal_sync_Mutex **)((int)register0x00000020 + -200) = m;
  LOCK();
  bVar18 = *(sdword *)(iVar15 + 0x40) == 0;
  if (bVar18) {
    *(sdword *)(iVar15 + 0x40) = 1;
  }
  UNLOCK();
  if (!bVar18) {
    *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6db4cd;
    internal_sync___Mutex__lockSlow(m);
    iVar15 = *(int *)((int)register0x00000020 + 8);
                    /* Unresolved local var: int32 new@[???] */
    m = *(internal_sync_Mutex **)((int)register0x00000020 + -200);
  }
  if (*(char *)(iVar15 + 0x161) == '\0') {
    uVar11 = *(uint *)((int)register0x00000020 + 0x20);
    if (2 < uVar11) goto LAB_006dc0f2;
    if ((*(char *)(iVar15 + 0xc0 + uVar11) == '\0') ||
       (*(int *)(iVar15 + 0x110 + uVar11 * 8) != *(int *)((int)register0x00000020 + -0x1f0)))
    goto LAB_006db545;
    piVar16 = *(internal_abi_ITab **)(iVar15 + 0x168);
    pvVar12 = *(void **)(iVar15 + 0x170);
  }
  else {
LAB_006db545:
    piVar16 = main_errDetached.tab;
    pvVar12 = main_errDetached.data;
  }
  if (piVar16 != (internal_abi_ITab *)0x0) {
    LOCK();
    psVar1 = (sdword *)(iVar15 + 0x40);
    sVar2 = *psVar1;
    *psVar1 = *psVar1 + -1;
    UNLOCK();
    if ((sdword)(sVar2 + -1) != 0) {
      *(internal_abi_ITab **)((int)register0x00000020 + -0x1e0) = piVar16;
      *(void **)((int)register0x00000020 + -0xb8) = pvVar12;
      *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6dbf3e;
      internal_sync___Mutex__unlockSlow(m,sVar2 + -1);
      piVar16 = *(internal_abi_ITab **)((int)register0x00000020 + -0x1e0);
      pvVar12 = *(void **)((int)register0x00000020 + -0xb8);
    }
    *(internal_abi_ITab **)((int)register0x00000020 + -0xe8) = piVar16;
    *(void **)((int)register0x00000020 + -0xe0) = pvVar12;
    *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6dbf65;
    runtime_deferreturn();
    return;
  }
  *(undefined8 *)((int)register0x00000020 + -0x1c0) = *(undefined8 *)(iVar15 + 0x70);
  *(undefined8 *)((int)register0x00000020 + -0x230) = in_XMM15_Qa;
  *(undefined8 *)((int)register0x00000020 + -0x228) = in_XMM15_Qb;
  *(undefined8 *)((int)register0x00000020 + -0x228) = in_XMM15_Qa;
  *(undefined8 *)((int)register0x00000020 + -0x220) = in_XMM15_Qb;
  piVar4 = *(internal_runtime_maps_Map **)(*(int *)(iVar15 + 0x48) + 0x1e0);
  *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6db599;
  runtime_mapaccess1_faststr
            ((internal_abi_MapType *)&DAT_00a6b890,piVar4,
             *(string *)((int)register0x00000020 + -0x2a8),&DAT_0075bd6b);
  *(undefined8 *)((int)register0x00000020 + -0x230) = *extraout_RAX_05;
  piVar4 = *(internal_runtime_maps_Map **)
            (*(int *)(*(int *)((int)register0x00000020 + 8) + 0x48) + 0x1e0);
  *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6db5cc;
  runtime_mapaccess1_faststr
            ((internal_abi_MapType *)&DAT_00a6b890,piVar4,
             *(string *)((int)register0x00000020 + -0x2a8),&DAT_0075b0c5);
  *(undefined8 *)((int)register0x00000020 + -0x228) = *extraout_RAX_06;
  piVar4 = *(internal_runtime_maps_Map **)
            (*(int *)(*(int *)((int)register0x00000020 + 8) + 0x48) + 0x1e0);
  *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6db605;
  runtime_mapaccess1_faststr
            ((internal_abi_MapType *)&DAT_00a6b890,piVar4,
             *(string *)((int)register0x00000020 + -0x2a8),
             "flowsbulk_writeflushbulk0bulk1<nil>MarchAprilmonthLocalfalsevaluefloat  -%sErrorlinuxfileshttpsimap2imap3imapspop3shostsclose&amp;&#34;&#39;RangeHTTP1HTTP2HTTP3%s %qAllowFoundchmodlstatcount (at defersweeptestRtestWexecWhchanexecRschedsudogtimergscanmheaptracepanicsleepslicegcing MB,  got= ...\n objs max=scav  ptr ] = (trap:init  ms, fault and  tab= tag= top=[...], fp:tls: SSLv3Early via arrayGreekint16int32int64uint8Slotssse41sse42ssse31562578125ClassparseRealmutf-8%s*%d:pathSHA-1P-224P-256P-384P-521ECDSA%s@%s, \n\r\tBUG:  from into with,\\\'\"`rangebad nconfigtun-fd%d:%d;SundayMondayFridayAugustminutesecondtime: GOROOTstring\n    \tStringFormat[]bytenetdnsdomaingophertelnetlisten.onionip+netsocketspliceacceptunusedactiveclosedCookiePragmaExpect</a>.\nLockedreadatTMPDIRrenameremovehangupkilledallow"
            );
  *(undefined8 *)((int)register0x00000020 + -0x220) = *extraout_RAX_07;
  *(undefined8 *)((int)register0x00000020 + -0x1b8) =
       *(undefined8 *)((int)register0x00000020 + -0x230);
  *(undefined8 *)((int)register0x00000020 + -0x1b0) =
       *(undefined8 *)((int)register0x00000020 + -0x228);
  *(undefined8 *)((int)register0x00000020 + -0x1b0) =
       *(undefined8 *)((int)register0x00000020 + -0x228);
  *(undefined8 *)((int)register0x00000020 + -0x1a8) =
       *(undefined8 *)((int)register0x00000020 + -0x220);
  iVar17 = *(int *)((int)register0x00000020 + 0x20);
  iVar15 = *(int *)((int)register0x00000020 + -0x1c0);
  if (iVar17 == 1) {
    iVar15 = 0x1000;
  }
  *(int *)((int)register0x00000020 + -0x1c0) = iVar15;
  iVar8 = 0;
  iVar10 = 0;
                    /* Unresolved local var: int count@[???] */
  uVar9 = *(undefined8 *)((int)register0x00000020 + -0x1d0);
  uVar7 = *(undefined8 *)((int)register0x00000020 + -0xb0);
  while( true ) {
    *(undefined8 *)((int)register0x00000020 + -0x1d0) = uVar9;
    *(int *)((int)register0x00000020 + -0x1d8) = iVar10;
    *(undefined8 *)((int)register0x00000020 + -0xb0) = uVar7;
    if (0x1f < iVar8) break;
    if (iVar15 <= iVar10) {
      uVar5 = 0;
      goto LAB_006db824;
    }
    *(int *)((int)register0x00000020 + -0x1c8) = iVar8;
    q = *(main_flowQueue **)(*(int *)((int)register0x00000020 + 8) + 0x48);
    *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6db718;
    main___flowQueue__take
              (q,iVar17,0x40,*(__uint8 *)((int)register0x00000020 + -0x2a8),SUB81(uVar9,0));
    if (extraout_DIL != '\0') {
      iVar17 = *(int *)((int)register0x00000020 + 0x20);
      uVar5 = 1;
      goto LAB_006db824;
    }
    if (extraout_RAX_08 == 0) {
      iVar17 = *(int *)((int)register0x00000020 + 0x20);
      uVar5 = 0;
      goto LAB_006db824;
    }
    *(int *)((int)register0x00000020 + -0x208) = extraout_RBX_00;
    *(int *)((int)register0x00000020 + -0xd0) = extraout_RAX_08;
    newLen = *(int *)((int)register0x00000020 + -0x1d8) + 2;
    uVar11 = *(uint *)((int)register0x00000020 + -0x1d0);
    if (uVar11 < newLen) {
      *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6db785;
      runtime_growslice(*(void **)((int)register0x00000020 + -0xb0),newLen,uVar11,2,
                        (internal_abi_Type *)&DAT_00a8a798,
                        *(runtime_slice *)((int)register0x00000020 + -0x2a8));
      iVar15 = *(int *)((int)register0x00000020 + -0x208);
      uVar11 = extraout_RCX_00;
      newLen = extraout_RBX_01;
      pvVar12 = extraout_RAX_09;
    }
    else {
      pvVar12 = *(void **)((int)register0x00000020 + -0xb0);
      iVar15 = extraout_RBX_00;
    }
    newLen_00 = newLen + iVar15;
    *(ushort *)((newLen - 2) + (int)pvVar12) = (ushort)iVar15 << 8 | (ushort)iVar15 >> 8;
    if (uVar11 < newLen_00) {
      *(uint *)((int)register0x00000020 + -0x1d8) = newLen;
      *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6db7ce;
      runtime_growslice(pvVar12,newLen_00,uVar11,iVar15,(internal_abi_Type *)&DAT_00a8a798,
                        *(runtime_slice *)((int)register0x00000020 + -0x2a8));
      uVar11 = extraout_RCX_01;
      pvVar12 = extraout_RAX_10;
      newLen_00 = extraout_RBX_02;
    }
                    /* Unresolved local var: bool more@[???]
                       Unresolved local var: []uint8 packet@[???] */
    *(uint *)((int)register0x00000020 + -0x1d0) = uVar11;
    *(void **)((int)register0x00000020 + -0xb0) = pvVar12;
    *(uint *)((int)register0x00000020 + -0x1d8) = newLen_00;
    *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6db694;
    runtime_memmove();
    iVar8 = *(int *)((int)register0x00000020 + -0x1c8) + 1;
    iVar17 = *(int *)((int)register0x00000020 + 0x20);
    iVar15 = *(int *)((int)register0x00000020 + -0x1c0);
    iVar10 = *(int *)((int)register0x00000020 + -0x1d8);
    uVar9 = *(undefined8 *)((int)register0x00000020 + -0x1d0);
    uVar7 = *(undefined8 *)((int)register0x00000020 + -0xb0);
  }
  uVar5 = 0;
LAB_006db824:
  *(undefined1 *)((int)register0x00000020 + -0x251) = uVar5;
  *(undefined8 *)((int)register0x00000020 + -0x2a8) =
       *(undefined8 *)((int)register0x00000020 + -0x1b8);
  *(undefined8 *)((int)register0x00000020 + -0x2a0) =
       *(undefined8 *)((int)register0x00000020 + -0x1b0);
  *(undefined8 *)((int)register0x00000020 + -0x2a0) =
       *(undefined8 *)((int)register0x00000020 + -0x1b0);
  *(undefined8 *)((int)register0x00000020 + -0x298) =
       *(undefined8 *)((int)register0x00000020 + -0x1a8);
  *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6db84a;
  main___Router__recordDropsLocked
            (*(main_Router **)((int)register0x00000020 + 8),iVar17,
             *(uint64 (*) [3])((int)register0x00000020 + -0x2a8));
  if (*(int *)((int)register0x00000020 + -0x1d8) == 0) {
                    /* Unresolved local var: int32 new@[???] */
    iVar15 = *(int *)((int)register0x00000020 + 8);
    iVar10 = *(int *)((int)register0x00000020 + -0x1d8);
  }
  else {
    *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6db879;
    time_Now(*(time_Time *)((int)register0x00000020 + -0x2a8));
    if (2 < *(uint *)((int)register0x00000020 + 0x20)) goto LAB_006dc0ed;
    iVar15 = extraout_RBX_03;
    if ((int)extraout_RAX_11 < 0) {
      iVar15 = ((extraout_RAX_11 & 0x7fffffffffffffff) >> 0x1e) + 0xdd7b17f80;
    }
    iVar17 = *(uint *)((int)register0x00000020 + 0x20) * 0x7a8;
    dVar19 = (double)(iVar15 * 1000000000 + (int)(sdword)((dword)extraout_RAX_11 & 0x3fffffff) +
                     -0x5e4dfc14c2e60000) / 1000000000.0;
    iVar15 = *(int *)((int)register0x00000020 + 8);
    *(undefined8 *)(iVar15 + 800 + iVar17) = 5;
    if (runtime_writeBarrier._0_4_ != 0) {
      *(double *)((int)register0x00000020 + -0x238) = dVar19;
      *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6db915;
      runtime_gcWriteBarrier1();
      *extraout_R11_00 = extraout_RDI_00;
      dVar19 = *(double *)((int)register0x00000020 + -0x238);
      iVar15 = extraout_RSI_00;
    }
    *(char **)(iVar15 + 0x318 + iVar17) =
         "writeflushbulk0bulk1<nil>MarchAprilmonthLocalfalsevaluefloat  -%sErrorlinuxfileshttpsimap2imap3imapspop3shostsclose&amp;&#34;&#39;RangeHTTP1HTTP2HTTP3%s %qAllowFoundchmodlstatcount (at defersweeptestRtestWexecWhchanexecRschedsudogtimergscanmheaptracepanicsleepslicegcing MB,  got= ...\n objs max=scav  ptr ] = (trap:init  ms, fault and  tab= tag= top=[...], fp:tls: SSLv3Early via arrayGreekint16int32int64uint8Slotssse41sse42ssse31562578125ClassparseRealmutf-8%s*%d:pathSHA-1P-224P-256P-384P-521ECDSA%s@%s, \n\r\tBUG:  from into with,\\\'\"`rangebad nconfigtun-fd%d:%d;SundayMondayFridayAugustminutesecondtime: GOROOTstring\n    \tStringFormat[]bytenetdnsdomaingophertelnetlisten.onionip+netsocketspliceacceptunusedactiveclosedCookiePragmaExpect</a>.\nLockedreadatTMPDIRrenameremovehangupkilledallow"
    ;
    *(double *)(iVar15 + 0x328 + iVar17) = dVar19;
    iVar10 = *(int *)((int)register0x00000020 + -0x1d8);
    *(int *)(iVar15 + 0x330 + iVar17) = iVar10;
  }
  LOCK();
  psVar1 = (sdword *)(iVar15 + 0x40);
  sVar2 = *psVar1;
  *psVar1 = *psVar1 + -1;
  UNLOCK();
  if ((sdword)(sVar2 + -1) == 0) {
    uVar9 = 0;
    iVar15 = iVar10;
  }
  else {
    *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6db968;
    internal_sync___Mutex__unlockSlow
              (*(internal_sync_Mutex **)((int)register0x00000020 + -200),sVar2 + -1);
    iVar15 = *(int *)((int)register0x00000020 + -0x1d8);
    iVar10 = *(int *)((int)register0x00000020 + -0x1d8);
    uVar9 = extraout_RBX_04;
  }
  if (iVar15 == 0) {
    if (*(char *)((int)register0x00000020 + -0x251) == '\0') {
      pcVar3 = *(code **)(*(int *)((int)register0x00000020 + 0x10) + 0x20);
      *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6db9c2;
      uVar9 = (*pcVar3)(*(undefined8 *)((int)register0x00000020 + 0x18),uVar9,pcVar3,iVar10);
      *(undefined8 *)((int)register0x00000020 + -0x90) = uVar9;
      pcVar3 = *(code **)(*(int *)((int)register0x00000020 + -0x1f8) + 0x20);
      *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6db9e2;
      uVar9 = (*pcVar3)(*(undefined8 *)((int)register0x00000020 + -0xc0));
      *(undefined8 *)((int)register0x00000020 + -0x98) = uVar9;
      uVar9 = *(undefined8 *)(*(int *)((int)register0x00000020 + 8) + 0x150);
      pcVar3 = *(code **)(*(int *)(*(int *)((int)register0x00000020 + 8) + 0x148) + 0x20);
      *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6dba06;
      uVar9 = (*pcVar3)(uVar9);
      if (2 < *(uint *)((int)register0x00000020 + 0x20)) goto LAB_006dc0e8;
      uVar7 = *(undefined8 *)
               (*(int *)((int)register0x00000020 + 8) + 0x130 +
               *(uint *)((int)register0x00000020 + 0x20) * 8);
      *(undefined8 *)((int)register0x00000020 + -0x80) = in_XMM15_Qa;
      *(undefined8 *)((int)register0x00000020 + -0x78) = in_XMM15_Qb;
      *(undefined8 *)((int)register0x00000020 + -0x70) = in_XMM15_Qa;
      *(undefined8 *)((int)register0x00000020 + -0x68) = in_XMM15_Qb;
      *(undefined8 *)((int)register0x00000020 + -0x60) = in_XMM15_Qa;
      *(undefined8 *)((int)register0x00000020 + -0x58) = in_XMM15_Qb;
      *(undefined8 *)((int)register0x00000020 + -0x50) = in_XMM15_Qa;
      *(undefined8 *)((int)register0x00000020 + -0x48) = in_XMM15_Qb;
      *(undefined8 *)((int)register0x00000020 + -0x50) =
           *(undefined8 *)((int)register0x00000020 + -0x90);
      *(int *)((int)register0x00000020 + -0x60) = *(int *)((int)register0x00000020 + -0x98);
      *(undefined8 *)((int)register0x00000020 + -0x70) = uVar9;
      *(undefined8 *)((int)register0x00000020 + -0x80) = uVar7;
      *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6dba94;
      runtime_selectgo((runtime_scase *)((int)register0x00000020 + -0x80),
                       (uint16 *)((int)register0x00000020 + -0x250),(uintptr *)0x0,0,4,true,
                       *(int *)((int)register0x00000020 + -0x98),~r1);
      if (extraout_RAX_12 != 0) {
        if (extraout_RAX_12 == 1) {
          *(internal_abi_ITab **)((int)register0x00000020 + -0xe8) = main_errDetached.tab;
          *(void **)((int)register0x00000020 + -0xe0) = main_errDetached.data;
          *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6dc065;
          runtime_deferreturn();
          return;
        }
        if (extraout_RAX_12 == 2) {
          *(internal_abi_ITab **)((int)register0x00000020 + -0xe8) = main_errDetached.tab;
          *(void **)((int)register0x00000020 + -0xe0) = main_errDetached.data;
          *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6dbfdf;
          runtime_deferreturn();
          return;
        }
        pcVar3 = *(code **)(*(int *)((int)register0x00000020 + 0x10) + 0x28);
        *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6dc00e;
        auVar20 = (*pcVar3)(*(undefined8 *)((int)register0x00000020 + 0x18));
        *(undefined1 (*) [16])((int)register0x00000020 + -0xe8) = auVar20;
        *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6dc025;
        runtime_deferreturn();
        return;
      }
    }
    else {
      *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6db9a7;
      runtime_mcall();
    }
    goto LAB_006db458;
  }
  *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6dbaaa;
  time_Now(*(time_Time *)((int)register0x00000020 + -0x2a8));
  *(undefined8 *)((int)register0x00000020 + -0x180) = extraout_RAX_13;
  *(undefined8 *)((int)register0x00000020 + -0x188) = extraout_RBX_05;
  *(undefined8 *)((int)register0x00000020 + -0xa0) = extraout_RCX_02;
  pcVar3 = *(code **)(*(int *)((int)register0x00000020 + 0x28) + 0x18);
  *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6dbaf3;
  (*pcVar3)(*(undefined8 *)((int)register0x00000020 + 0x30),
            *(undefined8 *)((int)register0x00000020 + -0xb0),
            *(undefined8 *)((int)register0x00000020 + -0x1d8),
            *(undefined8 *)((int)register0x00000020 + -0x1d0));
  *(undefined8 *)((int)register0x00000020 + -0x210) = extraout_RBX_06;
  *(undefined8 *)((int)register0x00000020 + -0x200) = extraout_RAX_14;
  *(undefined8 *)((int)register0x00000020 + -0xd8) = extraout_RCX_03;
  *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6dbb28;
  time_Since(*(time_Time *)((int)register0x00000020 + -0x2a8),
             *(time_Duration *)((int)register0x00000020 + -0x180));
  piVar16 = *(internal_abi_ITab **)((int)register0x00000020 + -0x210);
  if (piVar16 == (internal_abi_ITab *)0x0) {
    if (*(int *)((int)register0x00000020 + -0x200) == *(int *)((int)register0x00000020 + -0x1d8)) {
      pvVar12 = *(void **)((int)register0x00000020 + -0xd8);
    }
    else {
      pvVar12 = io_ErrShortWrite.data;
      piVar16 = io_ErrShortWrite.tab;
    }
  }
  else {
    pvVar12 = *(void **)((int)register0x00000020 + -0xd8);
  }
  *(undefined8 *)((int)register0x00000020 + -0x218) = extraout_RAX_15;
  if (piVar16 == (internal_abi_ITab *)0x0) {
    if (*(int *)((int)register0x00000020 + 0x38) == 0) {
      uVar9 = 0;
    }
    else {
      LOCK();
      bVar18 = *(sdword *)(*(int *)((int)register0x00000020 + 8) + 0x40) == 0;
      if (bVar18) {
        *(sdword *)(*(int *)((int)register0x00000020 + 8) + 0x40) = 1;
      }
      UNLOCK();
      if (!bVar18) {
        *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6dbbde;
        internal_sync___Mutex__lockSlow(*(internal_sync_Mutex **)((int)register0x00000020 + -200));
      }
      *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6dbbe5;
      time_Now(*(time_Time *)((int)register0x00000020 + -0x2a8));
      if (2 < *(uint *)((int)register0x00000020 + 0x20)) {
        *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6dc0e8;
        runtime_panicBounds();
LAB_006dc0e8:
        *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6dc0ed;
        runtime_panicBounds();
LAB_006dc0ed:
        *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6dc0f2;
        runtime_panicBounds();
LAB_006dc0f2:
        *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6dc0f7;
        runtime_panicBounds();
        r = extraout_RAX_21;
        flush = extraout_RCX_06;
        lane = extraout_RBX_10;
        in_RSI = extraout_RSI_02;
        in_RDI = extraout_RDI_02;
        in_R8 = extraout_R8;
        in_R9 = extraout_R9;
        goto LAB_006dc0f8;
      }
      iVar15 = extraout_RBX_07;
      if ((int)extraout_RAX_16 < 0) {
        iVar15 = ((extraout_RAX_16 & 0x7fffffffffffffff) >> 0x1e) + 0xdd7b17f80;
      }
      iVar17 = *(uint *)((int)register0x00000020 + 0x20) * 0x7a8;
      dVar19 = (double)(iVar15 * 1000000000 + (int)(sdword)((dword)extraout_RAX_16 & 0x3fffffff) +
                       -0x5e4dfc14c2e60000) / 1000000000.0;
      iVar15 = *(int *)((int)register0x00000020 + 8);
      *(undefined8 *)(iVar15 + 800 + iVar17) = 5;
      if (runtime_writeBarrier._0_4_ != 0) {
        *(double *)((int)register0x00000020 + -0x240) = dVar19;
        *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6dbc7f;
        runtime_gcWriteBarrier1();
        *extraout_R11_01 = extraout_RDI_01;
        dVar19 = *(double *)((int)register0x00000020 + -0x240);
        iVar15 = extraout_RSI_01;
      }
      *(char **)(iVar15 + 0x318 + iVar17) =
           "flushbulk0bulk1<nil>MarchAprilmonthLocalfalsevaluefloat  -%sErrorlinuxfileshttpsimap2imap3imapspop3shostsclose&amp;&#34;&#39;RangeHTTP1HTTP2HTTP3%s %qAllowFoundchmodlstatcount (at defersweeptestRtestWexecWhchanexecRschedsudogtimergscanmheaptracepanicsleepslicegcing MB,  got= ...\n objs max=scav  ptr ] = (trap:init  ms, fault and  tab= tag= top=[...], fp:tls: SSLv3Early via arrayGreekint16int32int64uint8Slotssse41sse42ssse31562578125ClassparseRealmutf-8%s*%d:pathSHA-1P-224P-256P-384P-521ECDSA%s@%s, \n\r\tBUG:  from into with,\\\'\"`rangebad nconfigtun-fd%d:%d;SundayMondayFridayAugustminutesecondtime: GOROOTstring\n    \tStringFormat[]bytenetdnsdomaingophertelnetlisten.onionip+netsocketspliceacceptunusedactiveclosedCookiePragmaExpect</a>.\nLockedreadatTMPDIRrenameremovehangupkilledallow"
      ;
      *(double *)(iVar15 + 0x328 + iVar17) = dVar19;
      *(undefined8 *)(iVar15 + 0x330 + iVar17) = *(undefined8 *)((int)register0x00000020 + -0x1d8);
                    /* Unresolved local var: int32 new@[???] */
      LOCK();
      psVar1 = (sdword *)(iVar15 + 0x40);
      sVar2 = *psVar1;
      *psVar1 = *psVar1 + -1;
      UNLOCK();
      if ((sdword)(sVar2 + -1) != 0) {
        *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6dbcd1;
        internal_sync___Mutex__unlockSlow
                  (*(internal_sync_Mutex **)((int)register0x00000020 + -200),sVar2 + -1);
      }
      *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6dbcd6;
      time_Now(*(time_Time *)((int)register0x00000020 + -0x2a8));
      *(undefined8 *)((int)register0x00000020 + -400) = extraout_RAX_17;
      *(undefined8 *)((int)register0x00000020 + -0x198) = extraout_RBX_08;
      *(undefined8 *)((int)register0x00000020 + -0xa8) = extraout_RCX_04;
      pcVar3 = (code *)**(undefined8 **)((int)register0x00000020 + 0x38);
      *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6dbcfb;
      auVar20 = (*pcVar3)();
      *(int *)((int)register0x00000020 + -0x210) = auVar20._0_8_;
      *(int *)((int)register0x00000020 + -0xd8) = auVar20._8_8_;
      *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6dbd28;
      time_Since(*(time_Time *)((int)register0x00000020 + -0x2a8),
                 *(time_Duration *)((int)register0x00000020 + -400));
      piVar16 = *(internal_abi_ITab **)((int)register0x00000020 + -0x210);
      pvVar12 = *(void **)((int)register0x00000020 + -0xd8);
      uVar9 = extraout_RAX_18;
    }
  }
  else {
    uVar9 = 0;
  }
  *(internal_abi_ITab **)((int)register0x00000020 + -0x210) = piVar16;
  *(void **)((int)register0x00000020 + -0xd8) = pvVar12;
  *(undefined8 *)((int)register0x00000020 + -0x1e8) = uVar9;
  LOCK();
  bVar18 = *(sdword *)(*(int *)((int)register0x00000020 + 8) + 0x40) == 0;
  if (bVar18) {
    *(sdword *)(*(int *)((int)register0x00000020 + 8) + 0x40) = 1;
  }
  UNLOCK();
  if (!bVar18) {
    *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6dbda5;
    internal_sync___Mutex__lockSlow(*(internal_sync_Mutex **)((int)register0x00000020 + -200));
  }
  *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6dbdaa;
  time_Now(*(time_Time *)((int)register0x00000020 + -0x2a8));
  *(undefined8 *)((int)register0x00000020 + -0x2a8) = extraout_RAX_19;
  *(undefined8 *)((int)register0x00000020 + -0x2a0) = extraout_RBX_09;
  *(undefined8 *)((int)register0x00000020 + -0x298) = extraout_RCX_05;
  *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6dbdfc;
  main___Router__finishSendLocked
            (*(main_Router **)((int)register0x00000020 + 8),*(int *)((int)register0x00000020 + 0x20)
             ,*(int *)((int)register0x00000020 + -0x1d8),*(int *)((int)register0x00000020 + -0x200),
             *(time_Duration *)((int)register0x00000020 + -0x218),
             *(time_Duration *)((int)register0x00000020 + -0x1e8),
             *(int *)((int)register0x00000020 + -0x210) != 0,
             *(time_Time *)((int)register0x00000020 + -0x2a8));
  iVar15 = *(int *)((int)register0x00000020 + -0x210);
  if (iVar15 != 0) {
                    /* Unresolved local var: int32 new@[???] */
    LOCK();
    psVar1 = (sdword *)(*(int *)((int)register0x00000020 + 8) + 0x40);
    sVar2 = *psVar1;
    *psVar1 = *psVar1 + -1;
    UNLOCK();
    if ((sdword)(sVar2 + -1) != 0) {
      *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6dc0a5;
      internal_sync___Mutex__unlockSlow
                (*(internal_sync_Mutex **)((int)register0x00000020 + -200),sVar2 + -1);
      iVar15 = *(int *)((int)register0x00000020 + -0x210);
    }
    *(int *)((int)register0x00000020 + -0xe8) = iVar15;
    *(undefined8 *)((int)register0x00000020 + -0xe0) =
         *(undefined8 *)((int)register0x00000020 + -0xd8);
    *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6dc0ca;
    runtime_deferreturn();
    return;
  }
  if (*(int *)((int)register0x00000020 + 0x20) != 1) {
                    /* Unresolved local var: int limit@[???] */
    *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6dbe3c;
    time_Since(*(time_Time *)((int)register0x00000020 + -0x2a8),
               *(time_Duration *)((int)register0x00000020 + -0x180));
    *(undefined8 *)((int)register0x00000020 + -0x1a0) = extraout_RAX_20;
    *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6dbe49;
    time_Now(*(time_Time *)((int)register0x00000020 + -0x2a8));
    iVar15 = *(int *)(*(int *)(*(int *)((int)register0x00000020 + 8) + 0x48) + 0x1a0);
    *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6dbe89;
    main___adaptiveBudget__observe
              ((main_adaptiveBudget *)(*(int *)((int)register0x00000020 + 8) + 0x50),
               *(int *)((int)register0x00000020 + -0x1d8),
               *(time_Duration *)((int)register0x00000020 + -0x1a0),0 < iVar15,
               *(time_Time *)((int)register0x00000020 + -0x2a8));
    iVar15 = *(int *)((int)register0x00000020 + 8);
    iVar17 = *(int *)(iVar15 + 0x68);
    iVar10 = *(int *)(iVar15 + 0x18);
    iVar8 = iVar17;
    if (iVar10 < iVar17) {
      iVar8 = iVar10;
    }
    if (0 < iVar10) {
      iVar17 = iVar8;
    }
    if (0x400000 < iVar17) {
      iVar17 = 0x400000;
    }
    iVar10 = 0x10000;
    if (0x10000 < iVar17) {
      iVar10 = iVar17;
    }
    *(int *)(*(int *)(iVar15 + 0x48) + 0x1b0) = iVar10;
  }
                    /* Unresolved local var: int32 new@[???] */
  LOCK();
  psVar1 = (sdword *)(*(int *)((int)register0x00000020 + 8) + 0x40);
  sVar2 = *psVar1;
  *psVar1 = *psVar1 + -1;
  UNLOCK();
  if ((sdword)(sVar2 + -1) != 0) {
    *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6dbf05;
    internal_sync___Mutex__unlockSlow
              (*(internal_sync_Mutex **)((int)register0x00000020 + -200),sVar2 + -1);
  }
  *(undefined8 *)((int)register0x00000020 + -0x2b0) = 0x6dbf11;
  runtime_mcall();
LAB_006db458:
  uVar9 = *(undefined8 *)((int)register0x00000020 + -0x1d0);
  uVar7 = *(undefined8 *)((int)register0x00000020 + -0xb0);
  goto LAB_006db468;
}

