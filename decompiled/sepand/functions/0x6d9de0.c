// rea decompile_all
// name: main.(*Router).admitReadBatch
// address: 0x6d9de0
// body: available
// range: 0x6d9de0-0x6da2bd inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main___Router__admitReadBatch(main_Router *r,____uint8 packets,uint64 generation [3],bool ~r0)

{
  sync_Mutex *psVar1;
  uint64 *puVar2;
  main_Policy *p;
  main_Router *r_00;
  map_string_uint64 m;
  internal_runtime_maps_Map *piVar3;
  main_flowQueue *q;
  runtime_hchan *prVar4;
  char extraout_AL;
  uint extraout_RAX;
  undefined8 *extraout_RAX_00;
  undefined8 *extraout_RAX_01;
  undefined8 *extraout_RAX_02;
  main_Router *extraout_RAX_03;
  int in_RCX;
  int extraout_RCX;
  int extraout_RCX_00;
  int extraout_RCX_01;
  int extraout_RCX_02;
  int iVar5;
  int extraout_RCX_03;
  sdword sVar6;
  undefined7 in_register_00000019;
  undefined8 *puVar7;
  undefined8 extraout_RBX;
  undefined8 *extraout_RBX_00;
  undefined1 *puVar8;
  undefined1 *unaff_RBP;
  undefined1 *puVar9;
  undefined8 uVar10;
  int iVar11;
  char extraout_DIL;
  undefined8 in_RDI;
  undefined8 extraout_RDI;
  internal_sync_Mutex *m_00;
  uint uVar12;
  int unaff_R14;
  bool bVar13;
  undefined8 in_XMM15_Qa;
  undefined8 in_XMM15_Qb;
  bool notify [3];
  int packet_len;
  int packet_cap;
  int key_len;
  uint64 before [3];
  uint8 *packet_ptr;
  
  puVar7 = (undefined8 *)CONCAT71(in_register_00000019,~r0);
code_r0x006d9de0:
  puVar8 = (undefined1 *)register0x00000020;
  puVar9 = unaff_RBP;
  if (*(undefined1 **)(unaff_R14 + 0x10) < (undefined1 *)((int)register0x00000020 + -0x80)) {
    puVar9 = (undefined1 *)((int)register0x00000020 + -8);
    *(undefined1 **)((int)register0x00000020 + -8) = unaff_RBP;
    puVar8 = (undefined1 *)((int)register0x00000020 + -0x100);
    *(undefined8 **)((int)register0x00000020 + 0x28) = puVar7;
                    /* Unresolved local var: int index@[???]
                       Unresolved local var: []uint8 packet@[???] */
    *(main_Router **)((int)register0x00000020 + 0x20) = r;
    *(int *)((int)register0x00000020 + 0x30) = in_RCX;
    *(undefined2 *)((int)register0x00000020 + -0xbb) = 0;
    *(undefined1 *)((int)register0x00000020 + -0xb9) = 0;
    iVar5 = 0;
    do {
      if (in_RCX <= iVar5) {
                    /* Unresolved local var: int lane@[???] */
        for (iVar5 = 0; iVar5 < 3; iVar5 = iVar5 + 1) {
          if (*(char *)((int)register0x00000020 + iVar5 + -0xbb) != '\0') {
            *(int *)((int)register0x00000020 + -0x90) = iVar5;
            prVar4 = (runtime_hchan *)r->notify[iVar5];
            *(undefined8 *)((int)register0x00000020 + -0x108) = 0x6da209;
            runtime_selectnbsend
                      (prVar4,(undefined1 *)((int)register0x00000020 + -0xb8),SUB81(iVar5,0));
            iVar5 = *(int *)((int)register0x00000020 + -0x90);
            *(undefined1 *)((int)register0x00000020 + iVar5 + -0xbb) = 0;
            r = *(main_Router **)((int)register0x00000020 + 0x20);
          }
        }
        return;
      }
      *(int *)((int)register0x00000020 + -0x70) = iVar5;
      *(undefined8 **)((int)register0x00000020 + -0x20) = puVar7;
      uVar10 = *puVar7;
      *(undefined8 *)((int)register0x00000020 + -0x38) = uVar10;
      *(undefined8 *)((int)register0x00000020 + -0xa0) = puVar7[1];
      *(undefined8 *)((int)register0x00000020 + -0x98) = puVar7[2];
      m_00 = &(r->mu).mu;
      *(internal_sync_Mutex **)((int)register0x00000020 + -0x30) = m_00;
      LOCK();
      bVar13 = (r->mu).mu.state == 0;
      if (bVar13) {
        (r->mu).mu.state = 1;
      }
      UNLOCK();
      if (!bVar13) {
        *(undefined8 *)((int)register0x00000020 + -0x108) = 0x6d9ea5;
        internal_sync___Mutex__lockSlow(m_00);
        uVar10 = *(undefined8 *)((int)register0x00000020 + -0x38);
                    /* Unresolved local var: int32 new@[???] */
        m_00 = *(internal_sync_Mutex **)((int)register0x00000020 + -0x30);
        r = *(main_Router **)((int)register0x00000020 + 0x20);
      }
      if (r->closed != false) {
        LOCK();
        psVar1 = &r->mu;
        sVar6 = (psVar1->mu).state;
        (psVar1->mu).state = (psVar1->mu).state + -1;
        UNLOCK();
        sVar6 = sVar6 + -1;
        if (sVar6 != 0) {
          *(undefined8 *)((int)register0x00000020 + -0x108) = 0x6da1cc;
          internal_sync___Mutex__unlockSlow(m_00,sVar6);
        }
        return;
      }
      p = r->outbound;
      *(undefined8 *)((int)register0x00000020 + -0x108) = 0x6d9f05;
      main___Policy__Permits(p,*(__uint8 *)((int)register0x00000020 + -0x100),SUB81(uVar10,0));
      if (extraout_AL == '\0') {
        r = *(main_Router **)((int)register0x00000020 + 0x20);
        r->dropped = r->dropped + 1;
        iVar5 = extraout_RCX;
      }
      else {
                    /* Unresolved local var: int lane@[???]
                       Unresolved local var: bool permitted@[???]
                       Unresolved local var: string key@[???] */
        r_00 = *(main_Router **)((int)register0x00000020 + 0x20);
        puVar2 = &r_00->readPackets;
        *puVar2 = *puVar2 + 1;
        *(undefined8 *)((int)register0x00000020 + -0x50) = in_XMM15_Qa;
        *(undefined8 *)((int)register0x00000020 + -0x48) = in_XMM15_Qb;
        *(undefined8 *)((int)register0x00000020 + -0x48) = in_XMM15_Qa;
        *(undefined8 *)((int)register0x00000020 + -0x40) = in_XMM15_Qb;
        *(undefined8 *)((int)register0x00000020 + -0x50) =
             *(undefined8 *)((int)register0x00000020 + 8);
        *(undefined8 *)((int)register0x00000020 + -0x48) =
             *(undefined8 *)((int)register0x00000020 + 0x10);
        *(undefined8 *)((int)register0x00000020 + -0x48) =
             *(undefined8 *)((int)register0x00000020 + 0x10);
        *(undefined8 *)((int)register0x00000020 + -0x40) =
             *(undefined8 *)((int)register0x00000020 + 0x18);
        *(undefined8 *)((int)register0x00000020 + -0x108) = 0x6d9f7f;
        main___Router__outboundSlot
                  (r_00,*(__uint8 *)((int)register0x00000020 + -0x100),
                   *(___3_uint64 *)((int)register0x00000020 + -0xe8),
                   *(int *)((int)register0x00000020 + -0x38),
                   *(string *)((int)register0x00000020 + -0xd0),
                   SUB81(*(undefined8 *)((int)register0x00000020 + -0xa0),0));
        if (extraout_DIL == '\0') {
          r = *(main_Router **)((int)register0x00000020 + 0x20);
        }
        else {
          if (2 < extraout_RAX) goto LAB_006da285;
          r = *(main_Router **)((int)register0x00000020 + 0x20);
          if ((r->active[extraout_RAX] != false) &&
             (*(uint64 *)((int)register0x00000020 + extraout_RAX * 8 + 8) ==
              r->generation[extraout_RAX])) {
            *(undefined8 *)((int)register0x00000020 + -0x28) = extraout_RBX;
            *(uint *)((int)register0x00000020 + -0x80) = extraout_RAX;
            *(int *)((int)register0x00000020 + -0x78) = extraout_RCX_00;
            *(undefined8 *)((int)register0x00000020 + -0xb8) = in_XMM15_Qa;
            *(undefined8 *)((int)register0x00000020 + -0xb0) = in_XMM15_Qb;
            *(undefined8 *)((int)register0x00000020 + -0xb0) = in_XMM15_Qa;
            *(undefined8 *)((int)register0x00000020 + -0xa8) = in_XMM15_Qb;
            m = r->queue->drops;
            *(undefined8 *)((int)register0x00000020 + -0x108) = 0x6da012;
            runtime_mapaccess1_faststr
                      ((internal_abi_MapType *)&DAT_00a6b890,(internal_runtime_maps_Map *)m,
                       *(string *)((int)register0x00000020 + -0x100),&DAT_0075bd6b);
            *(undefined8 *)((int)register0x00000020 + -0xb8) = *extraout_RAX_00;
            piVar3 = *(internal_runtime_maps_Map **)
                      (*(int *)(*(int *)((int)register0x00000020 + 0x20) + 0x48) + 0x1e0);
            *(undefined8 *)((int)register0x00000020 + -0x108) = 0x6da045;
            runtime_mapaccess1_faststr
                      ((internal_abi_MapType *)&DAT_00a6b890,piVar3,
                       *(string *)((int)register0x00000020 + -0x100),&DAT_0075b0c5);
            *(undefined8 *)((int)register0x00000020 + -0xb0) = *extraout_RAX_01;
            piVar3 = *(internal_runtime_maps_Map **)
                      (*(int *)(*(int *)((int)register0x00000020 + 0x20) + 0x48) + 0x1e0);
            *(undefined8 *)((int)register0x00000020 + -0x108) = 0x6da078;
            runtime_mapaccess1_faststr
                      ((internal_abi_MapType *)&DAT_00a6b890,piVar3,
                       *(string *)((int)register0x00000020 + -0x100),
                       "flowsbulk_writeflushbulk0bulk1<nil>MarchAprilmonthLocalfalsevaluefloat  -%sErrorlinuxfileshttpsimap2imap3imapspop3shostsclose&amp;&#34;&#39;RangeHTTP1HTTP2HTTP3%s %qAllowFoundchmodlstatcount (at defersweeptestRtestWexecWhchanexecRschedsudogtimergscanmheaptracepanicsleepslicegcing MB,  got= ...\n objs max=scav  ptr ] = (trap:init  ms, fault and  tab= tag= top=[...], fp:tls: SSLv3Early via arrayGreekint16int32int64uint8Slotssse41sse42ssse31562578125ClassparseRealmutf-8%s*%d:pathSHA-1P-224P-256P-384P-521ECDSA%s@%s, \n\r\tBUG:  from into with,\\\'\"`rangebad nconfigtun-fd%d:%d;SundayMondayFridayAugustminutesecondtime: GOROOTstring\n    \tStringFormat[]bytenetdnsdomaingophertelnetlisten.onionip+netsocketspliceacceptunusedactiveclosedCookiePragmaExpect</a>.\nLockedreadatTMPDIRrenameremovehangupkilledallow"
                      );
            *(undefined8 *)((int)register0x00000020 + -0xa8) = *extraout_RAX_02;
            *(undefined8 *)((int)register0x00000020 + -0x68) =
                 *(undefined8 *)((int)register0x00000020 + -0xb8);
            *(undefined8 *)((int)register0x00000020 + -0x60) =
                 *(undefined8 *)((int)register0x00000020 + -0xb0);
            *(undefined8 *)((int)register0x00000020 + -0x60) =
                 *(undefined8 *)((int)register0x00000020 + -0xb0);
            *(undefined8 *)((int)register0x00000020 + -0x58) =
                 *(undefined8 *)((int)register0x00000020 + -0xa8);
            *(undefined8 *)((int)register0x00000020 + -0x10) =
                 *(undefined8 *)((int)register0x00000020 + -0x78);
            *(undefined8 *)((int)register0x00000020 + -0x18) =
                 *(undefined8 *)((int)register0x00000020 + -0x28);
            q = *(main_flowQueue **)(*(int *)((int)register0x00000020 + 0x20) + 0x48);
            *(undefined8 *)((int)register0x00000020 + -0x108) = 0x6da0fb;
            main___flowQueue__putCarrier
                      (q,*(__uint8 *)((int)register0x00000020 + -0x100),
                       *(int *)((int)register0x00000020 + -0x38),
                       *(__string *)((int)register0x00000020 + -0xe8));
            *(undefined8 *)((int)register0x00000020 + -0x100) =
                 *(undefined8 *)((int)register0x00000020 + -0x68);
            *(undefined8 *)((int)register0x00000020 + -0xf8) =
                 *(undefined8 *)((int)register0x00000020 + -0x60);
            *(undefined8 *)((int)register0x00000020 + -0xf8) =
                 *(undefined8 *)((int)register0x00000020 + -0x60);
            *(undefined8 *)((int)register0x00000020 + -0xf0) =
                 *(undefined8 *)((int)register0x00000020 + -0x58);
            *(undefined8 *)((int)register0x00000020 + -0x108) = 0x6da12d;
            main___Router__recordDropsLocked
                      (*(main_Router **)((int)register0x00000020 + 0x20),
                       *(int *)((int)register0x00000020 + -0x80),
                       *(uint64 (*) [3])((int)register0x00000020 + -0x100));
            *(undefined1 *)
             ((int)register0x00000020 + *(int *)((int)register0x00000020 + -0x80) + -0xbb) = 1;
                    /* Unresolved local var: int32 new@[???] */
            r = *(main_Router **)((int)register0x00000020 + 0x20);
            iVar5 = extraout_RCX_01;
            goto code_r0x006da167;
          }
        }
        r->dropped = r->dropped + 1;
        if (2 < extraout_RAX) goto code_r0x006da280;
        r->carrierDiscardedPackets[extraout_RAX] = r->carrierDiscardedPackets[extraout_RAX] + 1;
        iVar5 = extraout_RCX_00;
      }
code_r0x006da167:
      LOCK();
      psVar1 = &r->mu;
      sVar6 = (psVar1->mu).state;
      (psVar1->mu).state = (psVar1->mu).state + -1;
      UNLOCK();
      sVar6 = sVar6 + -1;
      if (sVar6 != 0) {
        *(undefined8 *)((int)register0x00000020 + -0x108) = 0x6da185;
        internal_sync___Mutex__unlockSlow
                  (*(internal_sync_Mutex **)((int)register0x00000020 + -0x30),sVar6);
        r = *(main_Router **)((int)register0x00000020 + 0x20);
        iVar5 = extraout_RCX_02;
      }
      uVar12 = *(uint *)((int)register0x00000020 + -0x70);
      if (uVar12 - (uVar12 & 0xfffffffffffffff8) == 7) {
                    /* Unresolved local var: int lane@[???] */
        for (iVar11 = 0; iVar11 < 3; iVar11 = iVar11 + 1) {
          if (*(char *)((int)register0x00000020 + iVar11 + -0xbb) != '\0') {
            *(int *)((int)register0x00000020 + -0x88) = iVar11;
            prVar4 = (runtime_hchan *)r->notify[iVar11];
            *(undefined8 *)((int)register0x00000020 + -0x108) = 0x6da25d;
            runtime_selectnbsend
                      (prVar4,(undefined1 *)((int)register0x00000020 + -0xb8),SUB81(iVar5,0));
            iVar5 = *(int *)((int)register0x00000020 + -0x88);
            *(undefined1 *)((int)register0x00000020 + iVar5 + -0xbb) = 0;
            r = *(main_Router **)((int)register0x00000020 + 0x20);
            uVar12 = *(uint *)((int)register0x00000020 + -0x70);
            iVar11 = iVar5;
          }
        }
      }
      puVar7 = (undefined8 *)(*(int *)((int)register0x00000020 + -0x20) + 0x18);
      iVar5 = uVar12 + 1;
      in_RCX = *(int *)((int)register0x00000020 + 0x30);
    } while( true );
  }
  goto LAB_006da28b;
code_r0x006da280:
  *(undefined8 *)((int)register0x00000020 + -0x108) = 0x6da285;
  runtime_panicBounds();
LAB_006da285:
  *(undefined8 *)((int)register0x00000020 + -0x108) = 0x6da28a;
  runtime_panicBounds();
  r = extraout_RAX_03;
  in_RCX = extraout_RCX_03;
  puVar7 = extraout_RBX_00;
  in_RDI = extraout_RDI;
LAB_006da28b:
  *(main_Router **)(puVar8 + 0x20) = r;
  *(undefined8 **)(puVar8 + 0x28) = puVar7;
  *(int *)(puVar8 + 0x30) = in_RCX;
  *(undefined8 *)(puVar8 + 0x38) = in_RDI;
  *(undefined8 *)(puVar8 + -8) = 0x6da2a5;
  runtime_morestack_noctxt();
  r = *(main_Router **)(puVar8 + 0x20);
  puVar7 = *(undefined8 **)(puVar8 + 0x28);
  in_RCX = *(int *)(puVar8 + 0x30);
  in_RDI = *(undefined8 *)(puVar8 + 0x38);
  register0x00000020 = (BADSPACEBASE *)puVar8;
  unaff_RBP = puVar9;
  goto code_r0x006d9de0;
}

