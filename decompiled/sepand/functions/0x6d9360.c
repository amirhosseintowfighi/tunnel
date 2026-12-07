// rea decompile_all
// name: main.(*Router).collect
// address: 0x6d9360
// body: available
// range: 0x6d9360-0x6d99ee inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main___Router__collect(main_Router *r)

{
  sync_Mutex *psVar1;
  sync_Mutex *psVar2;
  string key;
  string key_00;
  string key_01;
  __uint8 _Var3;
  __uint8 packet;
  __uint8 packet_00;
  __uint8 packet_01;
  uint64 before_00 [3];
  ___3_uint64 epoch;
  __string flowKey;
  char extraout_AL;
  int ~r0;
  uint extraout_RAX;
  uint extraout_RAX_00;
  undefined8 *extraout_RAX_01;
  int *extraout_RAX_02;
  uint64 *extraout_RAX_03;
  bool selected;
  uint len;
  void *extraout_RCX;
  void *extraout_RCX_00;
  void *pvVar4;
  sdword sVar5;
  internal_abi_ITab *extraout_RBX;
  internal_abi_ITab *piVar6;
  char extraout_DIL;
  void *in_RDI;
  undefined8 extraout_RDI;
  void *extraout_RDI_00;
  undefined8 *extraout_R11;
  int unaff_R14;
  bool bVar7;
  uint64 in_XMM15_Qa;
  uint64 in_XMM15_Qb;
  uint8 *in_stack_fffffffffffffed0;
  uint8 *puVar8;
  int in_stack_fffffffffffffed8;
  int iVar9;
  uint64 in_stack_fffffffffffffee0;
  uint64 uVar10;
  error in_stack_fffffffffffffee8;
  int in_stack_fffffffffffffef8;
  string in_stack_ffffffffffffff00;
  uint8 *local_e8;
  int iStack_e0;
  uint64 local_d8;
  uint local_d0;
  uint local_c8;
  uint64 generation [3];
  int buffer_len;
  uint64 before [3];
  code *local_30;
  sync_WaitGroup *local_28;
  code **local_10;
  
                    /* Unresolved local var: []uint8 buffer@[???] */
  while (generation + 2 <= *(uint64 **)(unaff_R14 + 0x10)) {
    runtime_morestack_noctxt();
    in_RDI = extraout_RDI_00;
  }
  local_30 = main___Router__collect_deferwrap1;
  local_28 = &r->wg;
  local_10 = &local_30;
  if (r->readBatch != (func________uint8__error_ **)0x0) {
    main___Router__collectBatches(r);
    (**local_10)();
    return;
  }
  len = r->mtu + 1;
  runtime_makeslice((internal_abi_Type *)&DAT_00a8a798,len,len,in_RDI);
  do {
    while( true ) {
      if (r->bulkCarriers == 2) {
        LOCK();
        bVar7 = (r->mu).mu.state == 0;
        if (bVar7) {
          (r->mu).mu.state = 1;
        }
        UNLOCK();
        if (!bVar7) {
          internal_sync___Mutex__lockSlow(&(r->mu).mu);
                    /* Unresolved local var: int32 new@[???] */
        }
        generation[0] = r->generation[0];
        generation[1] = r->generation[1];
        generation[2] = r->generation[2];
        LOCK();
        psVar1 = &r->mu;
        sVar5 = (psVar1->mu).state;
        (psVar1->mu).state = (psVar1->mu).state + -1;
        UNLOCK();
        sVar5 = sVar5 + -1;
        if (sVar5 != 0) {
          internal_sync___Mutex__unlockSlow(&(r->mu).mu,sVar5);
        }
      }
      else {
        generation[0] = in_XMM15_Qa;
        generation[1] = in_XMM15_Qa;
        generation[2] = in_XMM15_Qb;
      }
      _Var3.len = in_stack_fffffffffffffed8;
      _Var3.array = in_stack_fffffffffffffed0;
      _Var3.cap = in_stack_fffffffffffffee0;
      (**r->readPacket)(_Var3,~r0,in_stack_fffffffffffffee8);
      if ((extraout_RBX != (internal_abi_ITab *)0x0) || (extraout_RAX == 0)) {
        LOCK();
        bVar7 = (r->mu).mu.state == 0;
        if (bVar7) {
          (r->mu).mu.state = 1;
        }
        UNLOCK();
        if (!bVar7) {
          internal_sync___Mutex__lockSlow(&(r->mu).mu);
                    /* Unresolved local var: int32 new@[???] */
        }
        pvVar4 = extraout_RCX;
        if (r->closed == false) {
          pvVar4 = extraout_RCX;
          piVar6 = extraout_RBX;
          if (extraout_RBX == (internal_abi_ITab *)0x0) {
            pvVar4 = io_EOF.data;
            piVar6 = io_EOF.tab;
          }
          (r->collectorError).tab = piVar6;
          if (runtime_writeBarrier._0_4_ != 0) {
            runtime_gcWriteBarrier2();
            *extraout_R11 = extraout_RCX_00;
            extraout_R11[1] = extraout_RDI;
            pvVar4 = extraout_RCX_00;
          }
          (r->collectorError).data = pvVar4;
        }
        runtime_selectnbsend((runtime_hchan *)r->notify[0],&local_e8,SUB81(pvVar4,0));
        runtime_selectnbsend((runtime_hchan *)r->notify[1],&local_e8,SUB81(r,0));
        runtime_selectnbsend((runtime_hchan *)r->notify[2],&local_e8,SUB81(r,0));
        LOCK();
        psVar1 = &r->mu;
        sVar5 = (psVar1->mu).state;
        (psVar1->mu).state = (psVar1->mu).state + -1;
        UNLOCK();
        sVar5 = sVar5 + -1;
        if (sVar5 != 0) {
          internal_sync___Mutex__unlockSlow(&(r->mu).mu,sVar5);
        }
        (**local_10)();
        return;
      }
      if (len < extraout_RAX) goto LAB_006d99c5;
      psVar1 = &r->mu;
      LOCK();
      bVar7 = (r->mu).mu.state == 0;
      if (bVar7) {
        (r->mu).mu.state = 1;
      }
      UNLOCK();
      local_d0 = extraout_RAX;
      if (!bVar7) {
        internal_sync___Mutex__lockSlow(&psVar1->mu);
                    /* Unresolved local var: int32 new@[???] */
      }
      if (r->closed != false) {
        LOCK();
        psVar2 = &r->mu;
        sVar5 = (psVar2->mu).state;
        (psVar2->mu).state = (psVar2->mu).state + -1;
        UNLOCK();
        sVar5 = sVar5 + -1;
        if (sVar5 != 0) {
          internal_sync___Mutex__unlockSlow(&psVar1->mu,sVar5);
        }
        (**local_10)();
        return;
      }
      packet.len = in_stack_fffffffffffffed8;
      packet.array = in_stack_fffffffffffffed0;
      packet.cap = in_stack_fffffffffffffee0;
      main___Policy__Permits(r->outbound,packet,SUB81(~r0,0));
      if (extraout_AL != '\0') break;
      r->dropped = r->dropped + 1;
                    /* Unresolved local var: int32 new@[???] */
      LOCK();
      psVar2 = &r->mu;
      sVar5 = (psVar2->mu).state;
      (psVar2->mu).state = (psVar2->mu).state + -1;
      UNLOCK();
      sVar5 = sVar5 + -1;
      if (sVar5 != 0) {
        internal_sync___Mutex__unlockSlow(&psVar1->mu,sVar5);
      }
    }
    r->readPackets = r->readPackets + 1;
    packet_00.len = in_stack_fffffffffffffed8;
    packet_00.array = in_stack_fffffffffffffed0;
    packet_00.cap = in_stack_fffffffffffffee0;
    epoch.cap = in_stack_fffffffffffffef8;
    epoch.array = (uint64 (*) [3])in_stack_fffffffffffffee8.tab;
    epoch.len = (int)in_stack_fffffffffffffee8.data;
    main___Router__outboundSlot(r,packet_00,epoch,~r0,in_stack_ffffffffffffff00,SUB81(local_d0,0));
    if (extraout_DIL == '\0') {
LAB_006d980a:
      r->dropped = r->dropped + 1;
      if (2 < extraout_RAX_00) {
        runtime_panicBounds();
code_r0x006d99c0:
        runtime_panicBounds();
LAB_006d99c5:
        runtime_panicBounds();
        runtime_deferreturn();
        return;
      }
      r->carrierDiscardedPackets[extraout_RAX_00] = r->carrierDiscardedPackets[extraout_RAX_00] + 1;
    }
    else {
      if (2 < extraout_RAX_00) goto code_r0x006d99c0;
      if (r->active[extraout_RAX_00] == false) goto LAB_006d980a;
      key.len = in_stack_fffffffffffffed8;
      key.str = in_stack_fffffffffffffed0;
      local_c8 = extraout_RAX_00;
      runtime_mapaccess1_faststr
                ((internal_abi_MapType *)&DAT_00a6b890,(internal_runtime_maps_Map *)r->queue->drops,
                 key,&DAT_0075bd6b);
      local_e8 = (uint8 *)*extraout_RAX_01;
      key_00.len = in_stack_fffffffffffffed8;
      key_00.str = in_stack_fffffffffffffed0;
      runtime_mapaccess1_faststr
                ((internal_abi_MapType *)&DAT_00a6b890,(internal_runtime_maps_Map *)r->queue->drops,
                 key_00,&DAT_0075b0c5);
      iStack_e0 = *extraout_RAX_02;
      key_01.len = in_stack_fffffffffffffed8;
      key_01.str = in_stack_fffffffffffffed0;
      runtime_mapaccess1_faststr
                ((internal_abi_MapType *)&DAT_00a6b890,(internal_runtime_maps_Map *)r->queue->drops,
                 key_01,
                 "flowsbulk_writeflushbulk0bulk1<nil>MarchAprilmonthLocalfalsevaluefloat  -%sErrorlinuxfileshttpsimap2imap3imapspop3shostsclose&amp;&#34;&#39;RangeHTTP1HTTP2HTTP3%s %qAllowFoundchmodlstatcount (at defersweeptestRtestWexecWhchanexecRschedsudogtimergscanmheaptracepanicsleepslicegcing MB,  got= ...\n objs max=scav  ptr ] = (trap:init  ms, fault and  tab= tag= top=[...], fp:tls: SSLv3Early via arrayGreekint16int32int64uint8Slotssse41sse42ssse31562578125ClassparseRealmutf-8%s*%d:pathSHA-1P-224P-256P-384P-521ECDSA%s@%s, \n\r\tBUG:  from into with,\\\'\"`rangebad nconfigtun-fd%d:%d;SundayMondayFridayAugustminutesecondtime: GOROOTstring\n    \tStringFormat[]bytenetdnsdomaingophertelnetlisten.onionip+netsocketspliceacceptunusedactiveclosedCookiePragmaExpect</a>.\nLockedreadatTMPDIRrenameremovehangupkilledallow"
                );
      iVar9 = iStack_e0;
      puVar8 = local_e8;
      uVar10 = *extraout_RAX_03;
      packet_01.len = in_stack_fffffffffffffed8;
      packet_01.array = in_stack_fffffffffffffed0;
      packet_01.cap = in_stack_fffffffffffffee0;
      flowKey.cap = in_stack_fffffffffffffef8;
      flowKey.array = (string *)in_stack_fffffffffffffee8.tab;
      flowKey.len = (int)in_stack_fffffffffffffee8.data;
      local_d8 = uVar10;
      main___flowQueue__putCarrier(r->queue,packet_01,~r0,flowKey);
      before_00[1] = iVar9;
      before_00[0] = (uint64)puVar8;
      before_00[2] = uVar10;
      main___Router__recordDropsLocked(r,local_c8,before_00);
      runtime_selectnbsend((runtime_hchan *)r->notify[local_c8],&local_e8,selected);
      in_stack_fffffffffffffed0 = puVar8;
      in_stack_fffffffffffffed8 = iVar9;
      in_stack_fffffffffffffee0 = uVar10;
                    /* Unresolved local var: int32 new@[???] */
    }
    LOCK();
    psVar2 = &r->mu;
    sVar5 = (psVar2->mu).state;
    (psVar2->mu).state = (psVar2->mu).state + -1;
    UNLOCK();
    sVar5 = sVar5 + -1;
    if (sVar5 != 0) {
      internal_sync___Mutex__unlockSlow(&psVar1->mu,sVar5);
    }
  } while( true );
}

