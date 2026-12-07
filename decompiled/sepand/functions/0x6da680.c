// rea decompile_all
// name: main.(*Router).Receive
// address: 0x6da680
// body: available
// range: 0x6da680-0x6da7a2 inclusive
// range: 0x6da7c1-0x6db204 inclusive
// non_contiguous: true
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Variable defined which should be unmapped: writeErr.itab */

void main___Router__Receive(main_Router *r,context_Context ctx,int lane,io_Reader input,error ~r0)

{
  sync_Mutex *m;
  sync_Mutex *psVar1;
  ushort uVar2;
  main_Router *pmVar3;
  __uint8 packet;
  __uint8 packet_00;
  __uint8 _Var4;
  error ~r2;
  __uint8 buf;
  __uint8 buf_00;
  error eVar5;
  error err;
  error err_00;
  char extraout_AL;
  byte extraout_AL_00;
  byte bVar6;
  char extraout_AL_01;
  char extraout_AL_02;
  uint64 extraout_RAX;
  undefined8 *extraout_RAX_00;
  undefined8 *extraout_RAX_01;
  undefined8 *extraout_RAX_02;
  undefined8 *extraout_RAX_03;
  undefined8 *puVar7;
  main_Router *pmVar8;
  undefined8 *extraout_RAX_04;
  undefined8 extraout_RAX_05;
  main_Router *extraout_RAX_06;
  int slot;
  main_Router *extraout_RAX_07;
  undefined8 *extraout_RAX_08;
  int extraout_RAX_09;
  func___bool **in_RCX;
  func___bool **stop;
  internal_abi_ITab *extraout_RCX;
  void *extraout_RCX_00;
  internal_abi_ITab *extraout_RCX_01;
  internal_abi_ITab *piVar9;
  sdword sVar10;
  func__ **f;
  internal_abi_Type *extraout_RBX;
  internal_abi_Type *extraout_RBX_00;
  int extraout_RBX_01;
  int extraout_RBX_02;
  internal_abi_ITab *extraout_RBX_03;
  internal_abi_Type *extraout_RBX_04;
  internal_abi_Type *t;
  internal_abi_Type *extraout_RBX_05;
  main_Router *in_RSI;
  undefined *extraout_RSI;
  undefined *puVar11;
  uint in_RDI;
  int extraout_RDI;
  void *extraout_RDI_00;
  void *~r0_00;
  void *extraout_RDI_01;
  void *~r0_01;
  void *extraout_RDI_02;
  void *extraout_RDI_03;
  void *~r0_02;
  void *~r0_03;
  void *extraout_RDI_04;
  void *pvVar12;
  void *extraout_RDI_05;
  undefined8 *in_R8;
  uint uVar13;
  main_Router *pmVar14;
  uint extraout_R8;
  int iVar15;
  int *extraout_R11;
  int *extraout_R11_00;
  int unaff_R14;
  bool bVar16;
  undefined8 in_XMM15_Qa;
  undefined8 in_XMM15_Qb;
  context_Context in_stack_fffffffffffffe20;
  internal_abi_ITab *in_stack_fffffffffffffe30;
  internal_abi_ITab *in_stack_fffffffffffffe38;
  void *in_stack_fffffffffffffe40;
  internal_abi_ITab *piStack_1b8;
  uintptr writeErr_itab;
  int packet_len;
  uintptr laneContext_itab;
  uintptr err_itab;
  runtime__defer local_178;
  runtime__defer local_148;
  runtime__defer local_118;
  undefined8 *local_e8;
  error ~r0_local;
  uint8 *writeErr_data;
  uint8 *laneContext_data;
  uint8 *err_data;
  undefined8 local_98;
  undefined8 uStack_90;
  undefined8 local_88;
  main_Router *pmStack_80;
  undefined8 *local_78;
  undefined8 uStack_70;
  undefined8 local_68;
  undefined8 uStack_60;
  undefined8 local_58;
  undefined8 uStack_50;
  undefined8 local_48;
  func__ *local_40 [2];
  func__ *local_30 [2];
  func__ *local_20;
  main_Router *local_18;
  
                    /* Unresolved local var: uint64 generation@[???]
                       Unresolved local var: context.Context laneContext@[???]
                       Unresolved local var: error err@[???]
                       Unresolved local var: []uint8 header@[???]
                       Unresolved local var: []uint8 packet@[???] */
  while (&local_178.fn <= *(undefined1 **)(unaff_R14 + 0x10)) {
    runtime_morestack_noctxt();
  }
  ~r2.data = in_stack_fffffffffffffe38;
  ~r2.tab = in_stack_fffffffffffffe30;
  main___Router__begin(r,in_RDI,true,in_RDI,in_stack_fffffffffffffe20,~r2);
  if (extraout_RDI != 0) {
    runtime_deferreturn();
    return;
  }
  local_20 = main___Router__Receive_deferwrap1;
  local_118.fn = &local_20;
  local_18 = r;
  runtime_deferprocStack(&local_118);
                    /* Unresolved local var: io.Closer closer@[???] */
  pmVar8 = in_RSI;
  if (in_RSI == (main_Router *)0x0) {
    iVar15 = 0;
    t = extraout_RBX;
    pvVar12 = extraout_RDI_00;
    goto LAB_006da7c1;
  }
  t = (internal_abi_Type *)in_RSI->poolCount;
  pvVar12 = *(void **)main__typeAssert_0;
  uVar13 = (uint)(dword)in_RSI->poolSlot;
  piVar9 = extraout_RCX;
  puVar11 = main__typeAssert_0;
LAB_006db16f:
  iVar15 = (uVar13 & (uint)pvVar12) * 0x10;
  if (*(internal_abi_Type **)(puVar11 + iVar15 + 8) != t) goto code_r0x006db185;
  iVar15 = *(int *)(puVar11 + iVar15 + 0x10);
  goto LAB_006da7c1;
code_r0x006db185:
  uVar13 = uVar13 + 1;
  if (*(internal_abi_Type **)(puVar11 + iVar15 + 8) == (internal_abi_Type *)0x0) {
    runtime_typeAssert((internal_abi_TypeAssert *)&main__typeAssert_0,t,piVar9);
    pmVar8 = in_RSI;
    iVar15 = extraout_RAX_09;
    t = extraout_RBX_05;
    pvVar12 = extraout_RDI_05;
LAB_006da7c1:
    if (iVar15 != 0) {
                    /* Unresolved local var: func()_bool * * stop@[???]
                       Unresolved local var: func()_bool * * stopRouter@[???] */
      runtime_mallocgcSmallScanNoHeaderSC3(0x18,(internal_abi_Type *)&DAT_00a99f18,true,pvVar12);
      *extraout_RAX_00 = main___Router__Receive_func1;
      extraout_RAX_00[1] = iVar15;
      puVar7 = extraout_RAX_00;
      if (runtime_writeBarrier._0_4_ != 0) {
        runtime_gcWriteBarrier1();
        *extraout_R11 = (int)in_R8;
        puVar7 = extraout_RAX_01;
      }
      puVar7[2] = in_R8;
      context_AfterFunc(in_stack_fffffffffffffe20,(func__ **)lane,in_RCX);
      local_30[0] = main___Router__Receive_deferwrap2;
      local_148.fn = local_30;
      runtime_deferprocStack(&local_148);
      runtime_mallocgcSmallScanNoHeaderSC3(0x18,(internal_abi_Type *)&DAT_00a99f18,true,~r0_00);
      *extraout_RAX_02 = main___Router__Receive_func2;
      extraout_RAX_02[1] = iVar15;
      puVar7 = extraout_RAX_02;
      if (runtime_writeBarrier._0_4_ != 0) {
        runtime_gcWriteBarrier1();
        *extraout_R11_00 = (int)in_R8;
        puVar7 = extraout_RAX_03;
      }
      puVar7[2] = in_R8;
      context_AfterFunc(in_stack_fffffffffffffe20,f,stop);
      local_40[0] = main___Router__Receive_deferwrap3;
      local_178.fn = local_40;
      runtime_deferprocStack(&local_178);
                    /* Unresolved local var: bufio.Reader * b@[???]
                       Unresolved local var: bufio.Reader * r@[???] */
      pmVar8 = in_RSI;
      t = extraout_RBX_00;
      pvVar12 = extraout_RDI_01;
    }
    if ((pmVar8 == (main_Router *)&PTR_DAT_00ad10f8) && (0xffff < (int)in_R8[1])) {
      local_e8 = in_R8;
    }
    else {
      runtime_newobject((internal_abi_Type *)&DAT_00abfd08,t);
      local_e8 = extraout_RAX_04;
      runtime_makeslice((internal_abi_Type *)&DAT_00a8a798,0x10000,0x10000,~r0_01);
      uStack_90 = 0x10000;
      local_88 = 0x10000;
      uStack_50 = 0xffffffffffffffff;
      local_48 = 0xffffffffffffffff;
      pvVar12 = extraout_RDI_02;
      local_98 = extraout_RAX_05;
      pmStack_80 = in_RSI;
      local_78 = in_R8;
      uStack_70 = in_XMM15_Qb;
      local_68 = in_XMM15_Qa;
      uStack_60 = in_XMM15_Qb;
      local_58 = in_XMM15_Qa;
      if (runtime_writeBarrier._0_4_ != 0) {
        runtime_wbMove((internal_abi_Type *)&DAT_00abfd08,local_e8,&local_98);
        pvVar12 = extraout_RDI_03;
      }
      *local_e8 = local_98;
      local_e8[1] = uStack_90;
      local_e8[2] = local_88;
      local_e8[3] = pmStack_80;
      local_e8[4] = local_78;
      local_e8[5] = uStack_70;
      local_e8[6] = local_68;
      local_e8[7] = uStack_60;
      local_e8[8] = local_58;
      local_e8[9] = uStack_50;
      local_e8[9] = uStack_50;
      local_e8[10] = local_48;
    }
    runtime_makeslice((internal_abi_Type *)&DAT_00a8a798,2,2,pvVar12);
    runtime_makeslice((internal_abi_Type *)&DAT_00a8a798,r->mtu,r->mtu,~r0_02);
    pmVar3 = (main_Router *)r->mtu;
LAB_006daaa7:
                    /* Unresolved local var: int n@[???]
                       Unresolved local var: int size@[???]
                       Unresolved local var: error writeErr@[???]
                       Unresolved local var: error err@[???] */
    ~r0_local = (error)(**(code **)(lane + 0x28))(in_RCX);
    if (~r0_local.tab != (internal_abi_ITab *)0x0) {
      runtime_deferreturn();
      return;
    }
    m = &r->mu;
    LOCK();
    bVar16 = (r->mu).mu.state == 0;
    if (bVar16) {
      (r->mu).mu.state = 1;
    }
    UNLOCK();
    if (!bVar16) {
      internal_sync___Mutex__lockSlow(&m->mu);
                    /* Unresolved local var: int32 new@[???] */
    }
    if (r->closed == false) {
      pmVar8 = r;
      if (2 < in_RDI) goto LAB_006db16a;
      if ((r->active[in_RDI] == false) || (r->generation[in_RDI] != extraout_RAX))
      goto LAB_006dab6c;
      piVar9 = (r->collectorError).tab;
      pvVar12 = (r->collectorError).data;
    }
    else {
LAB_006dab6c:
      piVar9 = main_errDetached.tab;
      pvVar12 = main_errDetached.data;
    }
    LOCK();
    psVar1 = &r->mu;
    sVar10 = (psVar1->mu).state;
    (psVar1->mu).state = (psVar1->mu).state + -1;
    UNLOCK();
    sVar10 = sVar10 + -1;
    if (sVar10 != 0) {
      internal_sync___Mutex__unlockSlow(&m->mu,sVar10);
    }
    if (piVar9 != (internal_abi_ITab *)0x0) {
      ~r0_local.tab = piVar9;
      ~r0_local.data = pvVar12;
      runtime_deferreturn();
      return;
    }
    buf.len = (int)in_stack_fffffffffffffe38;
    buf.array = (uint8 *)in_stack_fffffffffffffe30;
    buf.cap = (int)in_stack_fffffffffffffe40;
    err.data = (void *)writeErr_itab;
    err.tab = piStack_1b8;
    io_ReadAtLeast(in_stack_fffffffffffffe20,buf,0xad10f8,(int)local_e8,err);
    if (extraout_RBX_01 != 0) {
      runtime_deferreturn();
      return;
    }
    uVar2 = *(ushort *)extraout_RAX_06;
    pmVar14 = (main_Router *)(uint)(ushort)(uVar2 << 8 | uVar2 >> 8);
    if (r->mtu < (int)pmVar14) {
      runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,~r0_03);
      extraout_RAX_08[1] = 0x1d;
      *extraout_RAX_08 = &DAT_00765899;
      ~r0_local.tab = (internal_abi_ITab *)&PTR_DAT_00ad1138;
      runtime_deferreturn();
      return;
    }
    pmVar8 = extraout_RAX_06;
    if (pmVar3 < pmVar14) goto LAB_006db165;
    buf_00.len = (int)in_stack_fffffffffffffe38;
    buf_00.array = (uint8 *)in_stack_fffffffffffffe30;
    buf_00.cap = (int)in_stack_fffffffffffffe40;
    err_00.data = (void *)writeErr_itab;
    err_00.tab = piStack_1b8;
    io_ReadAtLeast(in_stack_fffffffffffffe20,buf_00,0xad10f8,(int)local_e8,err_00);
    if (extraout_RBX_02 != 0) {
      runtime_deferreturn();
      return;
    }
    LOCK();
    bVar16 = (r->mu).mu.state == 0;
    if (bVar16) {
      (r->mu).mu.state = 1;
    }
    UNLOCK();
    if (!bVar16) {
      internal_sync___Mutex__lockSlow(&m->mu);
    }
    if (r->closed == false) {
      if (2 < in_RDI) goto code_r0x006db160;
      if ((r->active[in_RDI] == false) || (r->generation[in_RDI] != extraout_RAX))
      goto LAB_006dad03;
      piVar9 = (r->collectorError).tab;
      pvVar12 = (r->collectorError).data;
    }
    else {
LAB_006dad03:
      piVar9 = main_errDetached.tab;
      pvVar12 = main_errDetached.data;
    }
    if (piVar9 == (internal_abi_ITab *)0x0) {
      packet.cap = (int)in_stack_fffffffffffffe30;
      packet.array = (uint8 *)in_stack_fffffffffffffe20.tab;
      packet.len = (int)in_stack_fffffffffffffe20.data;
      main___Policy__Permits(r->inbound,packet,SUB81(slot,0));
      if (extraout_AL == '\0') {
        bVar6 = 1;
      }
      else {
        packet_00.cap = (int)in_stack_fffffffffffffe30;
        packet_00.array = (uint8 *)in_stack_fffffffffffffe20.tab;
        packet_00.len = (int)in_stack_fffffffffffffe20.data;
        main___Router__permitsCarrier(r,packet_00,slot,SUB21(uVar2 >> 8,0));
        bVar6 = extraout_AL_00 ^ 1;
      }
    }
    else {
      bVar6 = 0;
    }
    if (bVar6 != 0) {
      r->dropped = r->dropped + 1;
      if (2 < in_RDI) goto LAB_006db157;
      r->carrierDiscardedPackets[in_RDI] = r->carrierDiscardedPackets[in_RDI] + 1;
                    /* Unresolved local var: int32 new@[???] */
      LOCK();
      psVar1 = &r->mu;
      sVar10 = (psVar1->mu).state;
      (psVar1->mu).state = (psVar1->mu).state + -1;
      UNLOCK();
      sVar10 = sVar10 + -1;
      if (sVar10 != 0) {
        internal_sync___Mutex__unlockSlow(&m->mu,sVar10);
      }
      goto LAB_006daaa7;
    }
    if (piVar9 != (internal_abi_ITab *)0x0) {
code_r0x006dae1d:
                    /* Unresolved local var: int32 new@[???] */
      LOCK();
      psVar1 = &r->mu;
      sVar10 = (psVar1->mu).state;
      (psVar1->mu).state = (psVar1->mu).state + -1;
      UNLOCK();
      sVar10 = sVar10 + -1;
      if (sVar10 != 0) {
        internal_sync___Mutex__unlockSlow(&m->mu,sVar10);
      }
      if (piVar9 != (internal_abi_ITab *)0x0) {
        ~r0_local.tab = piVar9;
        ~r0_local.data = pvVar12;
        runtime_deferreturn();
        return;
      }
      _Var4.cap = (int)in_stack_fffffffffffffe30;
      _Var4.array = (uint8 *)in_stack_fffffffffffffe20.tab;
      _Var4.len = (int)in_stack_fffffffffffffe20.data;
      eVar5.data = in_stack_fffffffffffffe40;
      eVar5.tab = in_stack_fffffffffffffe38;
      (**r->writePacket)(_Var4,slot,eVar5);
      LOCK();
      bVar16 = (r->mu).mu.state == 0;
      if (bVar16) {
        (r->mu).mu.state = 1;
      }
      UNLOCK();
      if (!bVar16) {
        internal_sync___Mutex__lockSlow(&m->mu);
      }
      main_isTunWouldBlock(in_stack_fffffffffffffe20,SUB81(extraout_RBX_03,0));
      writeErr_itab = (uintptr)extraout_RBX_03;
      if (extraout_AL_01 == '\0') {
        if (extraout_RBX_03 == (internal_abi_ITab *)0x0) {
          if (extraout_RAX_07 != pmVar14) goto LAB_006daf09;
          r->writtenPackets = r->writtenPackets + 1;
          if (2 < in_RDI) {
            runtime_panicBounds();
            pmVar8 = pmVar14;
            goto LAB_006db152;
          }
          r->carrierReceivedBytes[in_RDI] =
               (uint64)(pmVar14->active + (r->carrierReceivedBytes[in_RDI] - 0xc0));
        }
      }
      else {
LAB_006daf09:
        r->dropped = r->dropped + 1;
      }
      LOCK();
      psVar1 = &r->mu;
      sVar10 = (psVar1->mu).state;
      (psVar1->mu).state = (psVar1->mu).state + -1;
      UNLOCK();
      sVar10 = sVar10 + -1;
      if (sVar10 != 0) {
        internal_sync___Mutex__unlockSlow(&m->mu,sVar10);
      }
      if ((extraout_RBX_03 != (internal_abi_ITab *)0x0) &&
         (main_isTunWouldBlock(in_stack_fffffffffffffe20,SUB81(extraout_RBX_03,0)),
         extraout_AL_02 == '\0')) {
        ~r0_local.tab = extraout_RBX_03;
        ~r0_local.data = extraout_RCX_00;
        runtime_deferreturn();
        return;
      }
      goto LAB_006daaa7;
    }
    if (in_RDI < 3) {
      r->carrierReceivedValidatedBytes[in_RDI] =
           (uint64)(pmVar14->active + (r->carrierReceivedValidatedBytes[in_RDI] - 0xc0));
      goto code_r0x006dae1d;
    }
LAB_006db152:
    runtime_panicBounds();
LAB_006db157:
    runtime_panicBounds();
code_r0x006db160:
    runtime_panicBounds();
LAB_006db165:
    runtime_panicBounds();
LAB_006db16a:
    runtime_panicBounds();
    piVar9 = extraout_RCX_01;
    t = extraout_RBX_04;
    puVar11 = extraout_RSI;
    pvVar12 = extraout_RDI_04;
    uVar13 = extraout_R8;
  }
  goto LAB_006db16f;
}

