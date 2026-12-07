// rea decompile_all
// name: main.(*NativeServer).ServeHTTP
// address: 0x6e19e0
// body: available
// range: 0x6e19e0-0x6e1cbb inclusive
// range: 0x6e1cc0-0x6e1fc5 inclusive
// range: 0x6e1fd4-0x6e2490 inclusive
// non_contiguous: true
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Variable defined which should be unmapped: ready.len */

void main___NativeServer__ServeHTTP
               (main_NativeServer *n,net_http_ResponseWriter w,net_http_Request *r)

{
  uint8 *puVar1;
  internal_abi_Type *piVar2;
  internal_abi_ITab *piVar3;
  main_poolSizeChoice mVar4;
  time_Time ~r0;
  time_Time t;
  time_Time deadline;
  time_Time ~r0_00;
  time_Time t_00;
  time_Time deadline_00;
  time_Time deadline_01;
  time_Time deadline_02;
  time_Time ~r0_01;
  time_Time deadline_03;
  time_Time ~r0_02;
  time_Time t_01;
  main_TunConfig c;
  main_TunConfig c_00;
  string s;
  error ~r1;
  context_Context ctx;
  error ~r0_03;
  error ~r0_04;
  error ~r0_05;
  error ~r0_06;
  error ~r0_07;
  error ~r0_08;
  time_Time ~r0_09;
  time_Time ~r0_10;
  error err;
  __uint8 ~r0_11;
  error ~r1_00;
  __uint8 ~r1_01;
  main_poolSizeChoice *pmVar5;
  main_TunConfig *pmVar6;
  byte extraout_AL;
  byte bVar7;
  net_http_ResponseController *extraout_RAX;
  net_http_ResponseController *extraout_RAX_00;
  time_Duration d;
  int extraout_RAX_01;
  time_Duration d_00;
  int extraout_RAX_02;
  uint8 *ptr;
  int extraout_RAX_03;
  uintptr extraout_RAX_04;
  undefined **ppuVar8;
  uintptr extraout_RAX_05;
  uintptr extraout_RAX_06;
  main_deadlineWriter *extraout_RAX_07;
  runtime_funcval *extraout_RAX_08;
  runtime_funcval *extraout_RAX_09;
  runtime_funcval *extraout_RAX_10;
  runtime_funcval *extraout_RAX_11;
  runtime_funcval *prVar9;
  int extraout_RAX_12;
  undefined8 *extraout_RAX_13;
  int extraout_RAX_14;
  internal_abi_InterfaceType *extraout_RAX_15;
  int extraout_RAX_16;
  int extraout_RAX_17;
  internal_abi_Type *in_RCX;
  main_TunConfig *pmVar10;
  main_poolSizeChoice *pmVar11;
  main_poolSizeChoice *pmVar12;
  uintptr *~r0_12;
  undefined8 *extraout_RCX;
  runtime_hchan *~r0_13;
  main_poolSizeChoice *pmVar13;
  uint uVar14;
  int n_00;
  int extraout_RBX;
  int extraout_RBX_00;
  int extraout_RBX_01;
  uint8 *extraout_RBX_02;
  time_Timer *~r0_14;
  sdword sVar15;
  net_http_Request *in_RDI;
  void *~r0_15;
  void *extraout_RDI;
  void *~r0_16;
  void *extraout_RDI_00;
  void *~r0_17;
  void *extraout_RDI_01;
  int ~r0_18;
  int iVar16;
  bool ~r1_02;
  undefined8 extraout_R10;
  undefined8 uVar17;
  undefined8 extraout_R10_00;
  undefined8 *extraout_R11;
  uintptr *extraout_R11_00;
  uintptr *extraout_R11_01;
  int unaff_R14;
  internal_sync_Mutex in_XMM15_Qa;
  undefined8 in_XMM15_Qb;
  internal_abi_Type *piStack0000000000000018;
  net_http_Request *pnStack0000000000000020;
  main_poolSizeChoice amStackY_750 [128];
  string in_stack_fffffffffffffcb0;
  time_Location *in_stack_fffffffffffffcc0;
  internal_abi_ITab *in_stack_fffffffffffffcc8;
  internal_abi_ITab *in_stack_fffffffffffffcd0;
  time_Location *in_stack_fffffffffffffcd8;
  undefined1 in_stack_fffffffffffffce0 [168];
  io_Reader in_stack_fffffffffffffd88;
  internal_abi_ITab *in_stack_fffffffffffffd98;
  void *in_stack_fffffffffffffda0;
  undefined8 local_258;
  int ready_len;
  uintptr ctx_itab;
  runtime__defer local_230;
  runtime__defer local_200;
  runtime__defer local_1d0;
  net_http_ResponseController *local_1a0;
  undefined8 *local_198;
  uint8 *ready_ptr;
  uintptr local_188;
  uint8 *ctx_data;
  undefined8 *local_178;
  runtime_scase local_170;
  uintptr local_160;
  func__ *local_150 [2];
  runtime_scase local_140;
  uintptr local_130;
  undefined1 local_120 [24];
  internal_sync_Mutex iStack_108;
  undefined8 uStack_100;
  main_poolSizeChoice local_f8 [27];
  void *local_20;
  main_TunConfig *local_18;
  main_deadlineWriter *local_10;
  
  piStack0000000000000018 = in_RCX;
  pnStack0000000000000020 = in_RDI;
                    /* Unresolved local var: main.deadlineWriter * &writer@[???]
                       Unresolved local var: context.CancelFunc * * cancel@[???]
                       Unresolved local var: chan_error done@[???]
                       Unresolved local var: time.Timer * timer@[???]
                       Unresolved local var: int lane@[???]
                       Unresolved local var: int remaining@[???]
                       Unresolved local var: net/http.ResponseController * rc@[???]
                       Unresolved local var: func() * * detach@[???]
                       Unresolved local var: []uint8 readyBytes@[???]
                       Unresolved local var: string ready@[???]
                       Unresolved local var: error err@[???]
                       Unresolved local var: context.Context ctx@[???] */
  while (amStackY_750 + 0x90 <= *(main_poolSizeChoice **)(unaff_R14 + 0x10)) {
    runtime_morestack_noctxt();
  }
  LOCK();
  (n->requests).v = (n->requests).v + 1;
  UNLOCK();
  if ((pnStack0000000000000020->Method).len == 7) {
    puVar1 = (pnStack0000000000000020->Method).str;
    if (*(sdword *)puVar1 == 0x4e4e4f43) {
      if (*(short *)(puVar1 + 4) == 0x4345) {
        if (puVar1[6] == 0x54) {
          main___NativeServer__authorized
                    (n,pnStack0000000000000020,SUB81(piStack0000000000000018,0));
          bVar7 = extraout_AL ^ 1;
        }
        else {
          bVar7 = 1;
        }
      }
      else {
        bVar7 = 1;
      }
    }
    else {
      bVar7 = 1;
    }
  }
  else {
    bVar7 = 1;
  }
  if (bVar7 != 0) {
    if (((((pnStack0000000000000020->Method).len == 7) &&
         (puVar1 = (pnStack0000000000000020->Method).str, *(sdword *)puVar1 == 0x4e4e4f43)) &&
        (*(short *)(puVar1 + 4) == 0x4345)) && (puVar1[6] == 0x54)) {
      LOCK();
      (n->rejected).v = (n->rejected).v + 1;
      UNLOCK();
    }
    main___NativeServer__web(n,(net_http_ResponseWriter)in_stack_fffffffffffffcb0,r);
    runtime_deferreturn();
    return;
  }
  runtime_mallocgcSmallScanNoHeaderSC2
            (0x10,(internal_abi_Type *)&DAT_00a95d58,true,pnStack0000000000000020);
  (extraout_RAX->rw).tab = (internal_abi_ITab *)r;
  local_1a0 = extraout_RAX;
  if (runtime_writeBarrier._0_4_ != 0) {
    runtime_gcWriteBarrier1();
    *extraout_R11 = piStack0000000000000018;
    local_1a0 = extraout_RAX_00;
  }
  (local_1a0->rw).data = piStack0000000000000018;
  ~r0.loc = in_stack_fffffffffffffcc0;
  ~r0.wall = (uint64)in_stack_fffffffffffffcb0.str;
  ~r0.ext = in_stack_fffffffffffffcb0.len;
                    /* Unresolved local var: error err@[???] */
  time_Now(~r0);
  t.loc = in_stack_fffffffffffffcc0;
  t.wall = (uint64)in_stack_fffffffffffffcb0.str;
  t.ext = in_stack_fffffffffffffcb0.len;
  ~r0_09.ext = (int64)in_stack_fffffffffffffcd0;
  ~r0_09.wall = (uint64)in_stack_fffffffffffffcc8;
  ~r0_09.loc = in_stack_fffffffffffffcd8;
  time_Time_Add(t,d,~r0_09);
  deadline.loc = in_stack_fffffffffffffcc0;
  deadline.wall = (uint64)in_stack_fffffffffffffcb0.str;
  deadline.ext = in_stack_fffffffffffffcb0.len;
  ~r0_03.data = in_stack_fffffffffffffcd0;
  ~r0_03.tab = in_stack_fffffffffffffcc8;
  net_http___ResponseController__SetReadDeadline(local_1a0,deadline,~r0_03);
  if (extraout_RAX_01 != 0) {
    runtime_deferreturn();
    return;
  }
  ~r0_00.loc = in_stack_fffffffffffffcc0;
  ~r0_00.wall = (uint64)in_stack_fffffffffffffcb0.str;
  ~r0_00.ext = in_stack_fffffffffffffcb0.len;
                    /* Unresolved local var: error err@[???] */
  time_Now(~r0_00);
  t_00.loc = in_stack_fffffffffffffcc0;
  t_00.wall = (uint64)in_stack_fffffffffffffcb0.str;
  t_00.ext = in_stack_fffffffffffffcb0.len;
  ~r0_10.ext = (int64)in_stack_fffffffffffffcd0;
  ~r0_10.wall = (uint64)in_stack_fffffffffffffcc8;
  ~r0_10.loc = in_stack_fffffffffffffcd8;
  time_Time_Add(t_00,d_00,~r0_10);
  deadline_00.loc = in_stack_fffffffffffffcc0;
  deadline_00.wall = (uint64)in_stack_fffffffffffffcb0.str;
  deadline_00.ext = in_stack_fffffffffffffcb0.len;
  ~r0_04.data = in_stack_fffffffffffffcd0;
  ~r0_04.tab = in_stack_fffffffffffffcc8;
  net_http___ResponseController__SetWriteDeadline(local_1a0,deadline_00,~r0_04);
  if (extraout_RAX_02 != 0) {
    runtime_deferreturn();
    return;
  }
  (*(code *)r->ProtoMajor)(piStack0000000000000018,200);
  local_18 = &(n->cfg).Tun;
  sVar15 = 3;
  pmVar6 = local_18;
  pmVar5 = local_f8;
  do {
    pmVar11 = pmVar5;
    pmVar10 = pmVar6;
    mVar4 = pmVar10->BulkCarriers;
    *pmVar11 = pmVar10->Connections;
    pmVar11[1] = mVar4;
    mVar4 = pmVar10->PriorityQueueBytes;
    pmVar11[2] = *(main_poolSizeChoice *)&pmVar10->NativeTunReadBatch;
    pmVar11[3] = mVar4;
    mVar4 = *(main_poolSizeChoice *)&pmVar10->AdaptiveQueueShrink;
    pmVar11[4] = pmVar10->PriorityQueueAgeMS;
    pmVar11[5] = mVar4;
    mVar4 = (pmVar10->Name).len;
    pmVar11[6] = (main_poolSizeChoice)(pmVar10->Name).str;
    pmVar11[7] = mVar4;
    sVar15 = sVar15 + -1;
    pmVar6 = (main_TunConfig *)&pmVar10->LocalIP;
    pmVar5 = pmVar11 + 8;
  } while (sVar15 != 0);
  mVar4 = (pmVar10->LocalIP).len;
  pmVar11[8] = (main_poolSizeChoice)(pmVar10->LocalIP).str;
  pmVar11[9] = mVar4;
  puVar1 = (pmVar10->PeerIP).str;
  pmVar11[9] = (pmVar10->LocalIP).len;
  pmVar11[10] = (main_poolSizeChoice)puVar1;
  sVar15 = 3;
  pmVar5 = amStackY_750 + 0x80;
  pmVar11 = local_f8;
  do {
    pmVar13 = pmVar11;
    pmVar12 = pmVar5;
    mVar4 = pmVar13[1];
    *pmVar12 = *pmVar13;
    pmVar12[1] = mVar4;
    mVar4 = pmVar13[3];
    pmVar12[2] = pmVar13[2];
    pmVar12[3] = mVar4;
    mVar4 = pmVar13[5];
    pmVar12[4] = pmVar13[4];
    pmVar12[5] = mVar4;
    mVar4 = pmVar13[7];
    pmVar12[6] = pmVar13[6];
    pmVar12[7] = mVar4;
    sVar15 = sVar15 + -1;
    pmVar5 = pmVar12 + 8;
    pmVar11 = pmVar13 + 8;
  } while (sVar15 != 0);
  mVar4 = pmVar13[9];
  pmVar12[8] = pmVar13[8];
  pmVar12[9] = mVar4;
  mVar4 = pmVar13[10];
  pmVar12[9] = pmVar13[9];
  pmVar12[10] = mVar4;
  c._16_8_ = in_stack_fffffffffffffcc0;
  c.Connections = (main_poolSizeChoice)in_stack_fffffffffffffcb0.str;
  c.BulkCarriers = in_stack_fffffffffffffcb0.len;
  c.PriorityQueueBytes = (main_priorityQueueBytes)in_stack_fffffffffffffcc8;
  c.PriorityQueueAgeMS = (main_priorityQueueAgeMillis)in_stack_fffffffffffffcd0;
  c._40_8_ = in_stack_fffffffffffffcd8;
  c.Name.str = (uint8 *)in_stack_fffffffffffffce0._0_8_;
  c.Name.len = in_stack_fffffffffffffce0._8_8_;
  c.LocalIP.str = (uint8 *)in_stack_fffffffffffffce0._16_8_;
  c.LocalIP.len = in_stack_fffffffffffffce0._24_8_;
  c.PeerIP.str = (uint8 *)in_stack_fffffffffffffce0._32_8_;
  c.PeerIP.len = in_stack_fffffffffffffce0._40_8_;
  c.MTU = in_stack_fffffffffffffce0._48_8_;
  c.BatchBytes = in_stack_fffffffffffffce0._56_8_;
  c.ShapeMbps = (float64)in_stack_fffffffffffffce0._64_8_;
  c.LocalSources.array = (string *)in_stack_fffffffffffffce0._72_8_;
  c.LocalSources.len = in_stack_fffffffffffffce0._80_8_;
  c.LocalSources.cap = in_stack_fffffffffffffce0._88_8_;
  c.PeerDestinations.array = (string *)in_stack_fffffffffffffce0._96_8_;
  c.PeerDestinations.len = in_stack_fffffffffffffce0._104_8_;
  c.PeerDestinations.cap = in_stack_fffffffffffffce0._112_8_;
  c.PeerSources.array = (string *)in_stack_fffffffffffffce0._120_8_;
  c.PeerSources.len = in_stack_fffffffffffffce0._128_8_;
  c.PeerSources.cap = in_stack_fffffffffffffce0._136_8_;
  c.LocalDestinations.array = (string *)in_stack_fffffffffffffce0._144_8_;
  c.LocalDestinations.len = in_stack_fffffffffffffce0._152_8_;
  c.LocalDestinations.cap = in_stack_fffffffffffffce0._160_8_;
  ~r0_11.cap = (int)in_stack_fffffffffffffd98;
  ~r0_11.array = (uint8 *)in_stack_fffffffffffffd88.tab;
  ~r0_11.len = (int)in_stack_fffffffffffffd88.data;
  ~r1_01.len = local_258;
  ~r1_01.array = in_stack_fffffffffffffda0;
  ~r1_01.cap = ready_len;
  main_TunConfig_greeting(c,0,~r0_11,~r1_01);
  runtime_slicebytetostring((runtime_tmpBuf *)0x0,ptr,n_00,in_stack_fffffffffffffcb0);
                    /* Unresolved local var: error err@[???] */
  iVar16 = 0;
  if (r != (net_http_Request *)0x0) {
    piVar2 = (internal_abi_Type *)(r->Method).len;
    uVar14 = (uint)*(dword *)&r->URL;
    do {
      iVar16 = (uVar14 & *(uint *)main__typeAssert_3) * 0x10;
      if (*(internal_abi_Type **)(main__typeAssert_3 + iVar16 + 8) == piVar2) {
        iVar16 = *(int *)(main__typeAssert_3 + iVar16 + 0x10);
        goto LAB_006e1cce;
      }
      uVar14 = uVar14 + 1;
    } while (*(internal_abi_Type **)(main__typeAssert_3 + iVar16 + 8) != (internal_abi_Type *)0x0);
    runtime_typeAssert((internal_abi_TypeAssert *)&main__typeAssert_3,piVar2,(internal_abi_ITab *)r)
    ;
    iVar16 = extraout_RAX_17;
  }
LAB_006e1cce:
  s.len = (int)in_stack_fffffffffffffcc8;
  s.str = (uint8 *)in_stack_fffffffffffffcc0;
  err.data = in_stack_fffffffffffffcd8;
  err.tab = in_stack_fffffffffffffcd0;
  io_WriteString((io_Writer)in_stack_fffffffffffffcb0,s,iVar16,err);
  if (extraout_RBX != 0) {
    runtime_deferreturn();
    return;
  }
                    /* Unresolved local var: error err@[???] */
  net_http___ResponseController__Flush(local_1a0,(error)in_stack_fffffffffffffcb0);
  if (extraout_RAX_03 != 0) {
    runtime_deferreturn();
    return;
  }
  piVar3 = (pnStack0000000000000020->Body).tab;
  iVar16 = 0;
  if (piVar3 != (internal_abi_ITab *)0x0) {
    uVar14 = (uint)piVar3->Hash;
    do {
      iVar16 = (uVar14 & *(uint *)main__typeAssert_4) * 0x10;
      if (*(internal_abi_Type **)(main__typeAssert_4 + iVar16 + 8) == piVar3->Type) {
        iVar16 = *(int *)(main__typeAssert_4 + iVar16 + 0x10);
        goto LAB_006e1d46;
      }
      uVar14 = uVar14 + 1;
    } while (*(internal_abi_Type **)(main__typeAssert_4 + iVar16 + 8) != (internal_abi_Type *)0x0);
    local_20 = (pnStack0000000000000020->Body).data;
    runtime_typeAssert((internal_abi_TypeAssert *)&main__typeAssert_4,piVar3->Type,
                       (internal_abi_ITab *)pnStack0000000000000020);
    iVar16 = extraout_RAX_16;
  }
LAB_006e1d46:
  sVar15 = 3;
  pmVar5 = local_f8;
  pmVar6 = local_18;
  do {
    pmVar10 = pmVar6;
    pmVar11 = pmVar5;
    mVar4 = pmVar10->BulkCarriers;
    *pmVar11 = pmVar10->Connections;
    pmVar11[1] = mVar4;
    mVar4 = pmVar10->PriorityQueueBytes;
    pmVar11[2] = *(main_poolSizeChoice *)&pmVar10->NativeTunReadBatch;
    pmVar11[3] = mVar4;
    mVar4 = *(main_poolSizeChoice *)&pmVar10->AdaptiveQueueShrink;
    pmVar11[4] = pmVar10->PriorityQueueAgeMS;
    pmVar11[5] = mVar4;
    mVar4 = (pmVar10->Name).len;
    pmVar11[6] = (main_poolSizeChoice)(pmVar10->Name).str;
    pmVar11[7] = mVar4;
    sVar15 = sVar15 + -1;
    pmVar5 = pmVar11 + 8;
    pmVar6 = (main_TunConfig *)&pmVar10->LocalIP;
  } while (sVar15 != 0);
  mVar4 = (pmVar10->LocalIP).len;
  pmVar11[8] = (main_poolSizeChoice)(pmVar10->LocalIP).str;
  pmVar11[9] = mVar4;
  puVar1 = (pmVar10->PeerIP).str;
  pmVar11[9] = (pmVar10->LocalIP).len;
  pmVar11[10] = (main_poolSizeChoice)puVar1;
  sVar15 = 3;
  pmVar5 = amStackY_750 + 0x80;
  pmVar11 = local_f8;
  do {
    pmVar13 = pmVar11;
    pmVar12 = pmVar5;
    mVar4 = pmVar13[1];
    *pmVar12 = *pmVar13;
    pmVar12[1] = mVar4;
    mVar4 = pmVar13[3];
    pmVar12[2] = pmVar13[2];
    pmVar12[3] = mVar4;
    mVar4 = pmVar13[5];
    pmVar12[4] = pmVar13[4];
    pmVar12[5] = mVar4;
    mVar4 = pmVar13[7];
    pmVar12[6] = pmVar13[6];
    pmVar12[7] = mVar4;
    sVar15 = sVar15 + -1;
    pmVar5 = pmVar12 + 8;
    pmVar11 = pmVar13 + 8;
  } while (sVar15 != 0);
  mVar4 = pmVar13[9];
  pmVar12[8] = pmVar13[8];
  pmVar12[9] = mVar4;
  mVar4 = pmVar13[10];
  pmVar12[9] = pmVar13[9];
  pmVar12[10] = mVar4;
  c_00._16_8_ = in_stack_fffffffffffffcc0;
  c_00.Connections = (main_poolSizeChoice)in_stack_fffffffffffffcb0.str;
  c_00.BulkCarriers = in_stack_fffffffffffffcb0.len;
  c_00.PriorityQueueBytes = (main_priorityQueueBytes)in_stack_fffffffffffffcc8;
  c_00.PriorityQueueAgeMS = (main_priorityQueueAgeMillis)in_stack_fffffffffffffcd0;
  c_00._40_8_ = in_stack_fffffffffffffcd8;
  c_00.Name.str = (uint8 *)in_stack_fffffffffffffce0._0_8_;
  c_00.Name.len = in_stack_fffffffffffffce0._8_8_;
  c_00.LocalIP.str = (uint8 *)in_stack_fffffffffffffce0._16_8_;
  c_00.LocalIP.len = in_stack_fffffffffffffce0._24_8_;
  c_00.PeerIP.str = (uint8 *)in_stack_fffffffffffffce0._32_8_;
  c_00.PeerIP.len = in_stack_fffffffffffffce0._40_8_;
  c_00.MTU = in_stack_fffffffffffffce0._48_8_;
  c_00.BatchBytes = in_stack_fffffffffffffce0._56_8_;
  c_00.ShapeMbps = (float64)in_stack_fffffffffffffce0._64_8_;
  c_00.LocalSources.array = (string *)in_stack_fffffffffffffce0._72_8_;
  c_00.LocalSources.len = in_stack_fffffffffffffce0._80_8_;
  c_00.LocalSources.cap = in_stack_fffffffffffffce0._88_8_;
  c_00.PeerDestinations.array = (string *)in_stack_fffffffffffffce0._96_8_;
  c_00.PeerDestinations.len = in_stack_fffffffffffffce0._104_8_;
  c_00.PeerDestinations.cap = in_stack_fffffffffffffce0._112_8_;
  c_00.PeerSources.array = (string *)in_stack_fffffffffffffce0._120_8_;
  c_00.PeerSources.len = in_stack_fffffffffffffce0._128_8_;
  c_00.PeerSources.cap = in_stack_fffffffffffffce0._136_8_;
  c_00.LocalDestinations.array = (string *)in_stack_fffffffffffffce0._144_8_;
  c_00.LocalDestinations.len = in_stack_fffffffffffffce0._152_8_;
  c_00.LocalDestinations.cap = in_stack_fffffffffffffce0._160_8_;
  ~r1_00.data = in_stack_fffffffffffffda0;
  ~r1_00.tab = in_stack_fffffffffffffd98;
  main_TunConfig_readHello(c_00,in_stack_fffffffffffffd88,iVar16,~r1_00);
  if (extraout_RBX_00 != 0) {
    LOCK();
    (n->rejected).v = (n->rejected).v + 1;
    UNLOCK();
    runtime_deferreturn();
    return;
  }
  ppuVar8 = (undefined **)(pnStack0000000000000020->ctx).tab;
  if ((internal_abi_ITab *)ppuVar8 == (internal_abi_ITab *)0x0) {
    ppuVar8 = &PTR_DAT_00ad39e0;
    ~r0_12 = &runtime_zerobase;
  }
  else {
    ~r0_12 = (pnStack0000000000000020->ctx).data;
  }
  ~r1.data = in_stack_fffffffffffffcc8;
  ~r1.tab = (internal_abi_ITab *)in_stack_fffffffffffffcc0;
  main___NativeServer__attachLane
            (n,(context_Context)in_stack_fffffffffffffcb0,(int)ppuVar8,(func__ **)~r0_12,~r1);
  if (extraout_RBX_01 != 0) {
    LOCK();
    (n->rejected).v = (n->rejected).v + 1;
    UNLOCK();
    runtime_deferreturn();
    return;
  }
  LOCK();
  (n->attached).v = (n->attached).v + 1;
  UNLOCK();
  runtime_deferprocStack(&local_1d0);
  deadline_01.loc = in_stack_fffffffffffffcc0;
  deadline_01.wall = (uint64)in_stack_fffffffffffffcb0.str;
  deadline_01.ext = in_stack_fffffffffffffcb0.len;
  ~r0_05.data = in_stack_fffffffffffffcd0;
  ~r0_05.tab = in_stack_fffffffffffffcc8;
  net_http___ResponseController__SetReadDeadline(local_1a0,deadline_01,~r0_05);
  deadline_02.loc = in_stack_fffffffffffffcc0;
  deadline_02.wall = (uint64)in_stack_fffffffffffffcb0.str;
  deadline_02.ext = in_stack_fffffffffffffcb0.len;
  ~r0_06.data = in_stack_fffffffffffffcd0;
  ~r0_06.tab = in_stack_fffffffffffffcc8;
  net_http___ResponseController__SetWriteDeadline(local_1a0,deadline_02,~r0_06);
  ppuVar8 = (undefined **)(pnStack0000000000000020->ctx).tab;
  if ((internal_abi_ITab *)ppuVar8 == (internal_abi_ITab *)0x0) {
    ppuVar8 = &PTR_DAT_00ad39e0;
  }
  ctx.data = in_stack_fffffffffffffcc8;
  ctx.tab = (internal_abi_ITab *)in_stack_fffffffffffffcc0;
  context_WithCancel((context_Context)in_stack_fffffffffffffcb0,ctx,(context_CancelFunc **)ppuVar8);
  ctx_data = extraout_RBX_02;
  local_178 = extraout_RCX;
  runtime_deferprocStack(&local_200);
  runtime_makechan((internal_abi_ChanType *)&DAT_00a63dc8,2,~r0_13);
  local_188 = extraout_RAX_06;
  runtime_mallocgcSmallScanNoHeaderSC5(0x28,(internal_abi_Type *)&DAT_00ab2028,true,~r0_15);
  local_120._0_8_ = (internal_abi_InterfaceType *)0x0;
  ~r0_16 = extraout_RDI;
  iStack_108 = in_XMM15_Qa;
  uStack_100 = in_XMM15_Qb;
  local_10 = extraout_RAX_07;
  if (r != (net_http_Request *)0x0) {
    piVar2 = (internal_abi_Type *)(r->Method).len;
    ~r0_16 = *(void **)main__typeAssert_5;
    uVar14 = (uint)*(dword *)&r->URL;
    do {
      iVar16 = (uVar14 & (uint)~r0_16) * 0x10;
      if (*(internal_abi_Type **)(main__typeAssert_5 + iVar16 + 8) == piVar2) {
        local_120._0_8_ = *(undefined8 *)(main__typeAssert_5 + iVar16 + 0x10);
        goto LAB_006e1fd4;
      }
      uVar14 = uVar14 + 1;
    } while (*(internal_abi_Type **)(main__typeAssert_5 + iVar16 + 8) != (internal_abi_Type *)0x0);
    runtime_typeAssert((internal_abi_TypeAssert *)&main__typeAssert_5,piVar2,
                       (internal_abi_ITab *)local_120);
    local_120._0_8_ = extraout_RAX_15;
    ~r0_16 = extraout_RDI_01;
  }
LAB_006e1fd4:
  local_120._8_8_ = piStack0000000000000018;
  local_120._16_8_ = local_1a0;
  if (runtime_writeBarrier._0_4_ != 0) {
    runtime_wbMove((internal_abi_Type *)&DAT_00ab2028,local_10,local_120);
    ~r0_16 = extraout_RDI_00;
  }
  (local_10->writer).tab = (internal_abi_ITab *)local_120._0_8_;
  (local_10->writer).data = (void *)local_120._8_8_;
  local_10->controller = (net_http_ResponseController *)local_120._16_8_;
  (local_10->mu).mu = iStack_108;
  (local_10->mu).mu = iStack_108;
  *(undefined8 *)&local_10->stopped = uStack_100;
  runtime_mallocgcSmallScanNoHeaderSC6(0x38,(internal_abi_Type *)&DAT_00abbe20,true,~r0_16);
  extraout_RAX_08->fn = (uintptr)main___NativeServer__ServeHTTP_func1;
  prVar9 = extraout_RAX_08;
  if (runtime_writeBarrier._0_4_ != 0) {
    runtime_gcWriteBarrier4();
    *extraout_R11_00 = local_188;
    extraout_R11_00[1] = (uintptr)n;
    extraout_R11_00[2] = (uintptr)ctx_data;
    extraout_R11_00[3] = (uintptr)pnStack0000000000000020;
    prVar9 = extraout_RAX_09;
  }
  prVar9[1].fn = local_188;
  prVar9[2].fn = (uintptr)n;
  prVar9[3].fn = extraout_RAX_05;
  prVar9[4].fn = (uintptr)ctx_data;
  prVar9[5].fn = extraout_RAX_04;
  prVar9[6].fn = (uintptr)pnStack0000000000000020;
  runtime_newproc(prVar9);
  runtime_mallocgcSmallScanNoHeaderSC6(0x38,(internal_abi_Type *)&DAT_00abbd40,true,~r0_17);
  extraout_RAX_10->fn = (uintptr)main___NativeServer__ServeHTTP_func2;
  prVar9 = extraout_RAX_10;
  if (runtime_writeBarrier._0_4_ != 0) {
    runtime_gcWriteBarrier4();
    *extraout_R11_01 = local_188;
    extraout_R11_01[1] = (uintptr)n;
    extraout_R11_01[2] = (uintptr)ctx_data;
    extraout_R11_01[3] = (uintptr)local_10;
    prVar9 = extraout_RAX_11;
  }
  prVar9[1].fn = local_188;
  prVar9[2].fn = (uintptr)n;
  prVar9[3].fn = extraout_RAX_05;
  prVar9[4].fn = (uintptr)ctx_data;
  prVar9[5].fn = extraout_RAX_04;
  prVar9[6].fn = (uintptr)local_10;
  runtime_newproc(prVar9);
  local_140.c = (runtime_hchan *)(**(code **)(extraout_RAX_05 + 0x20))(ctx_data);
  local_130 = local_188;
  runtime_selectgo(&local_140,(uint16 *)((int)register0x00000020 + -0x260),(uintptr *)0x0,0,2,true,
                   ~r0_18,~r1_02);
  (*(code *)*local_178)();
  ~r0_01.loc = in_stack_fffffffffffffcc0;
  ~r0_01.wall = (uint64)in_stack_fffffffffffffcb0.str;
  ~r0_01.ext = in_stack_fffffffffffffcb0.len;
  time_Now(~r0_01);
  deadline_03.loc = in_stack_fffffffffffffcc0;
  deadline_03.wall = (uint64)in_stack_fffffffffffffcb0.str;
  deadline_03.ext = in_stack_fffffffffffffcb0.len;
  ~r0_07.data = in_stack_fffffffffffffcd0;
  ~r0_07.tab = in_stack_fffffffffffffcc8;
  net_http___ResponseController__SetReadDeadline(local_1a0,deadline_03,~r0_07);
  ~r0_02.loc = in_stack_fffffffffffffcc0;
  ~r0_02.wall = (uint64)in_stack_fffffffffffffcb0.str;
  ~r0_02.ext = in_stack_fffffffffffffcb0.len;
  time_Now(~r0_02);
  t_01.loc = in_stack_fffffffffffffcc0;
  t_01.wall = (uint64)in_stack_fffffffffffffcb0.str;
  t_01.ext = in_stack_fffffffffffffcb0.len;
  ~r0_08.data = in_stack_fffffffffffffcd0;
  ~r0_08.tab = in_stack_fffffffffffffcc8;
  main___deadlineWriter__SetWriteDeadline(local_10,t_01,~r0_08);
  (*(code *)((pnStack0000000000000020->Body).tab)->Fun[0])((pnStack0000000000000020->Body).data);
  time_NewTimer(2000000000,~r0_14);
  local_150[0] = main___NativeServer__ServeHTTP_deferwrap1;
  local_230.fn = local_150;
  iVar16 = 1;
  if (extraout_RAX_12 == 0) {
    iVar16 = 2;
  }
  local_198 = extraout_RAX_13;
  runtime_deferprocStack(&local_230);
  uVar17 = extraout_R10;
  while( true ) {
    if (iVar16 < 1) {
      runtime_deferreturn();
      return;
    }
    local_170.c = (runtime_hchan *)*local_198;
    local_160 = local_188;
    runtime_selectgo(&local_170,(uint16 *)((int)register0x00000020 + -0x268),(uintptr *)0x0,0,2,true
                     ,local_188,SUB81(uVar17,0));
    if (extraout_RAX_14 == 0) break;
    iVar16 = iVar16 + -1;
    uVar17 = extraout_R10_00;
  }
  runtime_deferreturn();
  return;
}

